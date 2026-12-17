import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

/// The plan's steps, dropped from under the thread's capsule (design system 69): one row per step on a glass card
/// with no header of its own, since the capsule above it is one. A tap on the capsule, a tap outside or a drag up
/// closes it.
struct PlanSteps: View {
    let steps: [StepVm]
    let rested: Bool
    let close: () -> Void
    @State private var shown = false

    /// More steps than this scroll inside the card.
    static let most = 8

    private var shape: RoundedRectangle { RoundedRectangle(cornerRadius: 26, style: .continuous) }

    var body: some View {
        let _ = Perf.hit("PlanPanel")
        // swiftlint:disable:next accessibility_trait_for_button - the empty tap only keeps a touch on the card
        Group {
            if steps.count > Self.most {
                ScrollView { rows }
                    .frame(height: CGFloat(Self.most) * CGFloat(48).grown)
                    .scrollBounceBehavior(.basedOnSize)
            } else {
                rows
            }
        }
        // The row it hangs from offers it that row's height: the card is as tall as its steps whatever it is offered.
        .fixedSize(horizontal: false, vertical: true)
        .glassEffect(Theme.glassOverContent, in: shape)
        .contentShape(shape)
        // A touch on the card stays on the card: without this it falls through to the dim, which closes the plan.
        .onTapGesture {}
        .gesture(DragGesture(minimumDistance: 12).onEnded { if $0.translation.height < -30 { close() } })
        .onAppear { shown = true }
        .accessibilityElement(children: .contain)
        .region("plan-panel")
    }

    /// The steps come a beat after the card, one after another.
    private var rows: some View {
        VStack(spacing: 0) {
            ForEach(Array(steps.enumerated()), id: \.offset) { i, st in
                PlanRow(step: st, now: PlanCount.isNow(st.state, rested: rested))
                    .opacity(shown ? 1 : 0)
                    .animation(.fade.delay(0.08 + Double(min(i, Self.most)) * 0.03), value: shown)
            }
        }
        .padding(.vertical, 8)
    }
}

/// One step, 17 pt on up to two lines and at least 44 tall: a check on a light circle when done, a dot in the
/// accent when it is in hand, the red × when it failed, a ring to do. Nothing in a plan pulses.
struct PlanRow: View {
    let step: StepVm
    let now: Bool

    var body: some View {
        let done = step.state == "done"
        HStack(alignment: .top, spacing: 12) {
            Group {
                if done {
                    Image(systemName: "checkmark").font(.scaled(size: 11, weight: .bold)).foregroundStyle(Theme.text2)
                        .frame(width: 20, height: 20)
                        .background(Circle().fill(Theme.overlay(0.12)))
                        .accessibilityHidden(true)
                } else if now, step.state == "failed" {
                    MarkGlyph(mark: .failed)
                } else if now {
                    Circle().fill(Theme.accent).frame(width: 10, height: 10)
                        .background(Circle().fill(Theme.accent.opacity(0.18)).frame(width: 18, height: 18))
                } else {
                    Circle().strokeBorder(Theme.text3, lineWidth: 1.8).frame(width: 18, height: 18)
                }
            }
            .frame(width: 22, height: CGFloat(22).grown)
            .transition(.opacity)
            Text(step.text)
                .font(.scaled(size: 17, weight: now ? .semibold : .regular))
                .foregroundStyle(now ? Theme.text : Theme.text2)
                .lineLimit(2)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 10)
        .frame(minHeight: CGFloat(44).grown)
        .animation(.fade, value: step.state)
        .accessibilityElement(children: .combine)
        .accessibilityValue(done ? "Done" : now ? "Now" : "To do")
        .accessibilityIdentifier("plan-step")
    }
}
