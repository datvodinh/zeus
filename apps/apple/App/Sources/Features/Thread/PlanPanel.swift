import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The plan panel (design system 42): the capsule grown open, its header where the capsule's parts were, then one row
/// per step (done, now, to do). It closes with the X, a tap outside or a drag up.
struct PlanPanel: View {
    let thread: ThreadVm
    let steps: [StepVm]
    let count: String
    let glyph: Mark
    let glass: Namespace.ID
    let close: () -> Void

    var body: some View {
        let _ = Perf.hit("PlanPanel")
        VStack(spacing: 0) {
            HStack(spacing: 9) {
                MarkGlyph(mark: glyph)
                Text(thread.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 0)
                Text(verbatim: count).font(Theme.mono(15)).foregroundStyle(Theme.text3).padding(.trailing, 13 - 9)
                Button(action: close) {
                    Image(systemName: "xmark").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text)
                        .frame(width: 44, height: 44)
                        .background(Circle().fill(Theme.overlay(0.1)))
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Close plan")
                .accessibilityIdentifier("plan-close")
            }
            .padding(.leading, 23)
            .padding(.trailing, 8)
            .frame(height: 44)
            ScrollView {
                VStack(spacing: 0) {
                    ForEach(Array(steps.enumerated()), id: \.offset) { _, st in
                        PlanRow(step: st)
                    }
                }
                .padding(.top, 6)
                .padding(.bottom, 14)
            }
            .frame(height: min(CGFloat(steps.count), 8) * 46 + 20)
            .scrollBounceBehavior(.basedOnSize)
        }
        .glassEffect(Theme.glass, in: RoundedRectangle(cornerRadius: 40, style: .continuous))
        .glassEffectID("plan", in: glass)
        .gesture(DragGesture(minimumDistance: 12).onEnded { if $0.translation.height < -30 { close() } })
        .accessibilityElement(children: .contain)
        .region("plan-panel")
    }
}

/// One step: a check on a light circle when done, the pulse dot now, a ring to do.
struct PlanRow: View {
    let step: StepVm
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var pulse = false

    var body: some View {
        let now = PlanCard.isNow(step)
        let done = step.state == "done"
        HStack(spacing: 12) {
            Group {
                if done {
                    Image(systemName: "checkmark").font(.scaled(size: 11, weight: .bold)).foregroundStyle(Theme.text2)
                        .frame(width: 20, height: 20)
                        .background(Circle().fill(Theme.overlay(0.12)))
                } else if now {
                    Circle().fill(Theme.text).frame(width: 10, height: 10)
                        .background(
                            Circle().stroke(Theme.text.opacity(pulse ? 0 : 0.5), lineWidth: 1.5)
                                .frame(width: pulse ? 22 : 10, height: pulse ? 22 : 10))
                } else {
                    Circle().strokeBorder(Theme.text3, lineWidth: 1.8).frame(width: 18, height: 18)
                }
            }
            .frame(width: 22)
            .transition(.opacity)
            Text(step.text)
                .font(.scaled(size: 19, weight: now ? .semibold : .regular))
                .foregroundStyle(now ? Theme.text : Theme.text2)
                .lineLimit(1)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 19)
        .frame(height: 46)
        .animation(.easeOut(duration: 0.2), value: step.state)
        .accessibilityElement(children: .combine)
        .accessibilityValue(done ? "Done" : now ? "Now" : "To do")
        .accessibilityIdentifier("plan-step")
        .onAppear {
            guard now, !still else { return }
            withAnimation(.easeOut(duration: 1.4).repeatForever(autoreverses: false)) { pulse = true }
        }
    }
}
