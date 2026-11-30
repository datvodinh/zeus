import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Merge, pinned under a pull request's page. It asks once: a row above it names the branch, the page dims, and a tap
/// outside backs out. It waits while a check fails or runs or the pull request is a draft, and goes once it is merged
/// or closed.
struct MergeBar: ViewModifier {
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let change: ChangeModel
    @Binding var asking: Bool

    func body(content: Content) -> some View {
        let p = change.pull(client)
        content
            .overlay {
                if asking {
                    Dim()
                        .ignoresSafeArea()
                        .contentShape(Rectangle())
                        .onTapGesture { asking = false }
                        .accessibilityLabel("Back out")
                        .accessibilityAddTraits(.isButton)
                        .accessibilityIdentifier("merge-back")
                        .transition(.opacity)
                }
            }
            .safeAreaBar(edge: .bottom) {
                if let p, Merge.shows(p) {
                    GlassEffectContainer(spacing: 12) {
                        VStack(spacing: 12) {
                            if asking {
                                Button {
                                    asking = false
                                    Task { await Merge.run(p, change: change, model: model) }
                                } label: {
                                    Merge.question(p, size: 19)
                                        .frame(maxWidth: .infinity)
                                        .frame(height: CGFloat(58).kit)
                                        .contentShape(Capsule())
                                }
                                .buttonStyle(.plain)
                                .glassEffect(.regular.interactive(), in: .capsule)
                                .accessibilityIdentifier("merge-confirm")
                            }
                            Button("Merge") { asking = true }
                                .buttonStyle(.pillPrimaryLarge)
                                .disabled(asking || change.merging || Merge.waits(p))
                                .accessibilityIdentifier("merge")
                        }
                    }
                    // Glass in a container does not take its button's own dimming.
                    .opacity(Merge.waits(p) ? 0.4 : 1)
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.bottom, nav.desk ? 20 : 4)
                }
            }
            .animation(.snappy(duration: 0.2), value: asking)
            .onChange(of: p?.state) { _, _ in asking = false }
    }
}

@MainActor
enum Merge {
    static func shows(_ p: PullVm) -> Bool { p.state == "open" || p.state == "draft" }

    static func waits(_ p: PullVm) -> Bool { p.state == "draft" || p.checks == "failed" || p.checks == "running" }

    static func question(_ p: PullVm, size: CGFloat) -> Text {
        Text("Merge into \(Text(verbatim: p.base).font(Theme.mono(size - 1, .medium)))")
            .font(.scaled(size: size, weight: .semibold))
            .foregroundStyle(Theme.text)
    }

    /// Merges the head you looked at. A production project asks for Face ID first.
    static func run(_ p: PullVm, change: ChangeModel, model: AppModel) async {
        guard !change.merging else { return }
        change.merging = true
        defer { change.merging = false }
        if model.project(p.project)?.env == "prod" {
            do {
                try await Passkeys.stepUp(model: model)
            } catch {
                model.show(error.localizedDescription)
                return
            }
        }
        var q = Protocol_V1_PrMerge()
        q.project = p.project
        q.repo = p.repo
        q.number = p.number
        q.headSha = p.headSha
        guard let r = await model.run(.prMerge(q)) else { return }
        if case .pullRequest(let now) = r.result { change.took(now) }
        model.haptic(.turnDone)
    }
}
