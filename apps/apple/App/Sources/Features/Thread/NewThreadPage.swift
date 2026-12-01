import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// iPhone: New thread from the Overview's plus (design system 51): an empty thread page with the keyboard up. The
/// capsule reads "New thread", the status row stays empty and the strip waits for a computer. The first message starts
/// the thread in the project; its page then takes this one's place. Back with nothing typed leaves nothing behind.
struct NewThreadPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let project: String
    /// What the model capsule chose before the first message; empty leaves the agent and the model to placement.
    @State private var harness = ""
    @State private var picked = ""

    var body: some View {
        VStack(spacing: 0) {
            VStack(spacing: 6) {
                HStack(spacing: 8) {
                    BackCircle { nav.desk ? nav.back() : dismiss() }
                    Text("New thread").font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                        .padding(.horizontal, 15)
                        .frame(maxWidth: .infinity, minHeight: CGFloat(44).kit, maxHeight: CGFloat(44).kit, alignment: .leading)
                        .glassEffect(Theme.glass, in: .capsule)
                        .accessibilityIdentifier("thread-capsule")
                    Color.clear.frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                }
                Color.clear.frame(height: 24)
            }
            .padding(.horizontal, Theme.S.edge)
            ScreenStrip(tv: ThreadView.empty, queued: true) {}
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 8)
            Spacer(minLength: 0)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .safeAreaBar(edge: .bottom) {
            Composer(
                placeholder: "Message thread", stream: "new-thread:\(project)",
                modelPick: ModelPick(harness: harness, model: picked, agents: ModelPick.threadAgents) { h, m in
                    harness = h
                    picked = m
                }
            ) { text, _ in
                let r = await model.run(
                    .threadSpawn(
                        .with {
                            $0.project = project
                            $0.goal = text
                            $0.harness = harness
                            $0.model = picked
                        }))
                guard case .threadDetail(let d)? = r?.result else { return false }
                model.haptic(.send)
                nav.replaceTop(with: .thread(d.thread.id))
                return true
            }
        }
        .background(Theme.bg.ignoresSafeArea())
        #if os(iOS)
            .toolbar(.hidden, for: .navigationBar)
        #endif
        .onAppear { nav.focusComposer += 1 }
        .region("new-thread-page")
    }
}

struct ThreadSkeleton: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: nav.compact ? 10 : 18) {
                if nav.compact {
                    SkeletonBlock(radius: 22).frame(maxWidth: .infinity).frame(height: 72)
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach([190, 150, 210, 170], id: \.self) { w in
                            HStack(spacing: 8) {
                                SkeletonBar(width: 40).frame(width: 52, alignment: .leading)
                                SkeletonBlock(radius: 9).frame(width: 18, height: 18).frame(width: 22)
                                SkeletonBar(width: CGFloat(w))
                            }
                            .padding(.horizontal, 10)
                            .frame(height: 44)
                        }
                    }
                } else {
                    GhostWindow().frame(maxWidth: .infinity).aspectRatio(16 / 10, contentMode: .fit)
                    VStack(alignment: .leading, spacing: 12) {
                        ForEach([170, 210, 140], id: \.self) { w in
                            HStack(spacing: 10) {
                                SkeletonBlock(radius: 9).frame(width: 18, height: 18)
                                SkeletonBar(width: CGFloat(w))
                            }
                        }
                    }
                    .padding(16)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
                    VStack(alignment: .leading, spacing: 8) {
                        SkeletonBar(width: 280)
                        SkeletonBar(width: 250)
                        SkeletonBar(width: 120)
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 8)
        }
    }
}
