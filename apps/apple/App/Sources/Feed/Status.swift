import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The plan as an itinerary: a 10 pt dot on a hairline per step. Done steps in text2, the current one a white dot
/// with a pulsing ring (a white "Needs you" label when it waits on you, the red × when it failed), the next ones in
/// text3.
struct PlanCard: View {
    let steps: [StepVm]
    var failed = false
    var needsYou = false
    /// A list that is not a plan (the daily brief): no "Plan" header and no time column.
    var plain = false
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var pulse = false

    var body: some View {
        let now = steps.firstIndex { PlanCard.isNow($0) }
        VStack(alignment: .leading, spacing: 0) {
            if !plain { Header(text: "Plan") }
            ForEach(Array(steps.enumerated()), id: \.offset) { i, s in
                let done = s.state == "done"
                let current = i == now
                HStack(alignment: .top, spacing: 12) {
                    if !plain {
                        Text(verbatim: s.doneMs > 0 ? Fmt.clock(s.doneMs) : "")
                            .font(Theme.mono(14))
                            .foregroundStyle(Theme.text3)
                            .frame(width: CGFloat(58).grown, alignment: .leading)
                            .padding(.top, 1)
                            .accessibilityIdentifier(s.doneMs > 0 ? "step-time" : "")
                    }
                    ZStack(alignment: .top) {
                        if i < steps.count - 1 {
                            Rectangle().fill(Theme.bg4).frame(width: 1).padding(.top, 14).frame(maxHeight: .infinity)
                        }
                        Group {
                            if current, failed || s.state == "failed" {
                                MarkGlyph(mark: .failed)
                            } else if current {
                                Circle().fill(Theme.text).frame(width: 10, height: 10)
                                    .background(Circle().stroke(Theme.text.opacity(pulse ? 0 : 0.5), lineWidth: 1.5)
                                        .frame(width: pulse ? 22 : 10, height: pulse ? 22 : 10))
                            } else {
                                Circle().fill(done ? Theme.text2 : Color.clear)
                                    .overlay(Circle().strokeBorder(done ? Color.clear : Theme.text3, lineWidth: 1.5))
                                    .frame(width: 10, height: 10)
                            }
                        }
                        .frame(width: 14, height: 14)
                        .padding(.top, 4)
                    }
                    .frame(width: 22)
                    VStack(alignment: .leading, spacing: 6) {
                        Text(s.text)
                            .font(.scaled(size: Theme.mac ? 13 : 16, weight: current ? .semibold : .regular))
                            .foregroundStyle(done ? Theme.text2 : current ? Theme.text : Theme.text3)
                        if current, needsYou {
                            Text("Needs you")
                                .font(.scaled(size: 13, weight: .semibold))
                                .foregroundStyle(Theme.ink)
                                .padding(.horizontal, 10)
                                .frame(height: 24)
                                .background(Capsule().fill(Theme.needsYou))
                        }
                    }
                    .padding(.bottom, i < steps.count - 1 ? 14 : 0)
                    Spacer(minLength: 0)
                }
                .animation(.easeOut(duration: 0.25), value: s.state)
            }
        }
        .padding(.vertical, 4)
        .frame(maxWidth: .infinity, alignment: .leading)
        .onAppear {
            guard !still else { return }
            withAnimation(.easeOut(duration: 1.4).repeatForever(autoreverses: false)) { pulse = true }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("checklist")
    }

    static func isNow(_ s: StepVm) -> Bool { ["now", "doing", "in_progress", "failed"].contains(s.state) }
}

/// The glass capsule under the navigation bar: the current plan step, or Reconnecting.
struct ActivityCapsule: View {
    let text: String
    var count = ""
    var spinning = true
    var icon = ""

    var body: some View {
        HStack(spacing: 7) {
            if spinning { Spinner(size: Theme.mac ? 10 : 12, line: 1.5) }
            if !icon.isEmpty { Image(systemName: icon).font(.scaled(size: Theme.mac ? 11 : 12, weight: .semibold)) }
            Text(text).font(.scaled(size: Theme.mac ? 12 : 14)).foregroundStyle(Theme.text).lineLimit(1)
            if !count.isEmpty { Text(count).font(.scaled(size: Theme.mac ? 12 : 14)).foregroundStyle(Theme.text2) }
        }
        .padding(.horizontal, 14)
        .frame(height: Theme.mac ? 30 : 36)
        .glassEffect(.regular.interactive(), in: .capsule)
    }
}

/// The status shapes: a word always goes with one, never color alone. Running is a pulsing white dot, needs you a white
/// rounded square, then clock, check, pause, a ring for offline and the only red, a circled × for failed.
enum Mark {
    case running, needsYou, scheduled, done, paused, offline, failed, none
}

struct MarkGlyph: View {
    let mark: Mark
    var ink = false
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var dim = false

    var body: some View {
        let c = ink ? Theme.ink : Theme.text
        Group {
            switch mark {
            case .running:
                Circle().fill(c).frame(width: 8, height: 8)
                    .opacity(dim ? 0.3 : 1)
                    .onAppear {
                        guard !still else { return }
                        withAnimation(.easeInOut(duration: 0.8).repeatForever(autoreverses: true)) { dim = true }
                    }
            case .needsYou: RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(c).frame(width: 9, height: 9)
            case .scheduled: Image(systemName: "clock").font(.scaled(size: 11, weight: .semibold))
            case .done: Image(systemName: "checkmark").font(.scaled(size: 10, weight: .bold))
            case .paused: Image(systemName: "pause").font(.scaled(size: 10, weight: .bold))
            case .offline: Circle().strokeBorder(c, lineWidth: 1.6).frame(width: 9, height: 9)
            case .failed:
                Circle().fill(Theme.danger).frame(width: 14, height: 14)
                    .overlay(Image(systemName: "xmark").font(.scaled(size: 7, weight: .heavy)).foregroundStyle(.white))
            case .none: EmptyView()
            }
        }
        .frame(width: mark == .none ? 0 : 14, height: 14)
        .accessibilityHidden(true)
    }
}

extension ThreadVm {
    var mark: Mark {
        switch state {
        case "working": inTurn ? .running : .none
        case "needs_you": .needsYou
        case "done", "review_ready": .done
        case "failed": .failed
        case "paused": .paused
        default: .none
        }
    }
}

/// A thread's state glyph for lists, cards and the sidebar.
struct StatusGlyph: View {
    let thread: ThreadVm

    var body: some View {
        MarkGlyph(mark: thread.mark)
    }
}

/// The status line under a name: glyph, then the words in 14 pt secondary, shimmering only during a turn.
struct StatusLine: View {
    let thread: ThreadVm
    var inverted = false

    var body: some View {
        HStack(spacing: 6) {
            MarkGlyph(mark: thread.mark, ink: inverted)
            Text(thread.stateLine)
                .font(Theme.F.status)
                .lineLimit(1)
                .modifier(StatusText(inverted: inverted, active: thread.inTurn))
        }
    }
}

/// A glyph and words: the one way a status is written (cards, rows, the agenda).
struct StatusWords: View {
    let mark: Mark
    let text: Text
    var strong = false
    var ink = false

    init(_ mark: Mark, _ text: Text, strong: Bool = false, ink: Bool = false) {
        self.mark = mark
        self.text = text
        self.strong = strong
        self.ink = ink
    }

    init(_ mark: Mark, _ words: String, strong: Bool = false, ink: Bool = false) {
        self.init(mark, Text(words), strong: strong, ink: ink)
    }

    var body: some View {
        HStack(spacing: 6) {
            MarkGlyph(mark: mark, ink: ink)
            text
                .font(strong ? Theme.F.status.weight(.semibold) : Theme.F.status)
                .foregroundStyle(ink ? Theme.ink.opacity(0.55) : strong ? Theme.text : Theme.text2)
                .lineLimit(1)
        }
    }
}

private struct StatusText: ViewModifier {
    let inverted: Bool
    let active: Bool

    func body(content: Content) -> some View {
        if inverted {
            content.foregroundStyle(Theme.ink.opacity(0.55))
        } else if active {
            content.shimmer()
        } else {
            content.foregroundStyle(Theme.text2)
        }
    }
}
