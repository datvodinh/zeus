import ClientKit
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct PlanPanel: View {
    @Environment(\.slim) private var slim
    let tv: ThreadView
    let look: Look
    let most: CGFloat
    @State private var high: CGFloat = 0

    var body: some View {
        let shape = Theme.rounded(Kit.pick(22, pad: 22, mac: 18))
        ScrollView {
            VStack(spacing: 0) {
                ForEach(Array(tv.plan.enumerated()), id: \.offset) { i, step in row(step, i) }
            }
            .padding(8)
            .onGeometryChange(for: CGFloat.self) {
                $0.size.height
            } action: {
                high = $0
            }
        }
        .scrollBounceBehavior(.basedOnSize)
        .scrollIndicators(.never)
        .frame(height: min(max(high, 1), most))
        .background(Theme.glassMenu, in: shape)
        .clipShape(shape)
        .glassEffect(.regular, in: shape)
        .frame(maxWidth: slim ? .infinity : 372)
        .padding(.horizontal, 10)
        .padding(.top, Kit.pick(0, pad: 12, mac: 14))
        .region("plan-panel")
    }

    private func row(_ step: StepVm, _ i: Int) -> some View {
        let done = step.state == "done"
        let now = !done && i + 1 == tv.step?.at
        return HStack(spacing: 12) {
            Text(verbatim: step.text)
                .words(.body, now ? .semibold : nil)
                .foregroundStyle(done ? Theme.text3 : now ? Theme.text : Theme.text2)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
            if done {
                Image(systemName: "checkmark").font(.drawn(Kit.pointer ? 11 : 14, .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
            } else if now, tv.thread?.phase() == .busy {
                Face(look, mood: Work(words: step.text).mood, size: Kit.pointer ? 24 : 30)
                    .padding(EdgeInsets(top: -6, leading: 0, bottom: -6, trailing: -4))
            }
        }
        .padding(.horizontal, Kit.pointer ? 10 : 12)
        .padding(.vertical, Kit.pointer ? 5 : 8)
        .frame(minHeight: CGFloat(Kit.pointer ? 28 : 40).grown)
        .accessibilityElement(children: .combine)
        .accessibilityValue(done ? "done" : now ? "now" : "todo")
        .accessibilityIdentifier("plan-step")
    }
}
