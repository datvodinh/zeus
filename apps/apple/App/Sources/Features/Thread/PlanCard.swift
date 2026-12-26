import AppRules
import ClientKit
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct PlanCard: View {
    private static let most = 8
    let tv: ThreadView
    let look: Look
    let asks: Bool
    let close: () -> Void
    @State private var shown = false

    var body: some View {
        let shape = Theme.rounded(Kit.now.radius.card)
        Group {
            if tv.plan.count > Self.most {
                ScrollView { rows }.scrollBounceBehavior(.basedOnSize).frame(height: CGFloat(Self.most) * CGFloat(46).grown)
            } else {
                rows
            }
        }
        .fixedSize(horizontal: false, vertical: true)
        .background(Theme.glassAsk, in: shape)
        .clipShape(shape)
        .glassEffect(.regular, in: shape)
        .padding(.horizontal, 16)
        .simultaneousGesture(DragGesture(minimumDistance: 12).onEnded { if $0.translation.height < -30 { close() } })
        .onAppear { shown = true }
        .accessibilityElement(children: .contain)
        .region("plan-panel")
    }

    private var rows: some View {
        let over = tv.thread?.phase(asked: asks) == .done
        let at = tv.step?.at
        return VStack(spacing: 0) {
            ForEach(Array(tv.plan.enumerated()), id: \.offset) { i, step in
                PlanRow(step: step, done: over || step.state == "done", now: !over && i + 1 == at, look: look, mood: mood)
                    .opacity(shown ? 1 : 0)
                    .animation(.fade.delay(0.06 + Double(min(i, Self.most)) * 0.03), value: shown)
            }
        }
        .padding(.vertical, 8)
    }

    private var mood: Mood? { tv.thread.flatMap { Now.thread(tv, $0, asks: asks, beside: false).mood } }
}

private struct PlanRow: View {
    let step: StepVm
    let done: Bool
    let now: Bool
    let look: Look
    let mood: Mood?

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            mark.frame(width: 24, height: Role.body.line)
            Text(verbatim: step.text)
                .words(.body, now ? .semibold : nil)
                .foregroundStyle(now ? Theme.text : done ? Theme.text3 : Theme.text2)
                .lineLimit(2)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 10)
        .frame(minHeight: CGFloat(44).grown)
        .animation(.fade, value: done)
        .accessibilityElement(children: .combine)
        .accessibilityValue(done ? "done" : now ? "now" : "todo")
        .accessibilityIdentifier("plan-step")
    }

    @ViewBuilder private var mark: some View {
        if done {
            Image(systemName: "checkmark").font(.drawn(14, .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
        } else if now, step.state == "failed" {
            Image(systemName: "xmark").font(.drawn(14, .bold)).foregroundStyle(Theme.danger).accessibilityHidden(true)
        } else if now, let mood {
            Face(look, mood: mood, size: 30).padding(-3)
        } else {
            Circle().strokeBorder(now ? Theme.text : Theme.text3, lineWidth: 1.6).frame(width: 17, height: 17)
        }
    }
}
