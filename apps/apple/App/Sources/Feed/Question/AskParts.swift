import AppRules
import ClientKit
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct AskCard<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        let side: CGFloat = Kit.pick(10, pad: 12, mac: 12)
        VStack(alignment: .leading, spacing: 0) { content }
            .modifier(KeepsLines(beside: 2 * side))
            .padding(side)
            .card(Kit.now.radius.ask)
            .accessibilityElement(children: .contain)
    }
}

struct Corner {
    var icon = "xmark"
    var label = "Close"
    let id: String
    let action: () -> Void

    static func tuck(_ action: (() -> Void)?) -> Self? {
        action.map { Self(icon: "chevron.down", label: "Write a Message", id: "question-fold", action: $0) }
    }
}

struct AskWords<Line: View>: View {
    private let question: String
    private let look: Look?
    private let who: String
    private let reason: String
    private let step: String
    private let at: String
    private let corner: Corner?
    private let line: Line
    private var opens: (() -> Void)?

    init(
        question: String, look: Look? = nil, who: String = "", reason: String = "", step: String = "", at: String = "", corner: Corner? = nil,
        @ViewBuilder line: () -> Line = { EmptyView() }
    ) {
        self.question = question
        self.look = look
        self.who = who
        self.reason = reason
        self.step = step
        self.at = at
        self.corner = corner
        self.line = line()
    }

    func opening(_ opens: (() -> Void)?) -> Self {
        var words = self
        words.opens = opens
        return words
    }

    private var asked: Bool { look != nil || !who.isEmpty || !step.isEmpty || !at.isEmpty }

    var body: some View {
        VStack(alignment: .leading, spacing: Kit.pick(7, pad: 6, mac: 5)) {
            if !reason.isEmpty {
                Text(verbatim: reason)
                    .font(.drawn(Kit.pick(13, pad: 13, mac: 12), .semibold))
                    .foregroundStyle(Theme.danger)
                    .lineLimit(2)
                    .fixedSize(horizontal: false, vertical: true)
                    .modifier(StandsStill(cuts: true))
            } else if asked {
                from
            }
            Text(verbatim: question)
                .words(question.count > 130 ? .chat : .ask, question.count > 130 ? .semibold : nil)
                .foregroundStyle(Theme.text)
                .balanced()
                .modifier(StandsStill(cuts: true))
                .accessibilityIdentifier("item-title")
            line
        }
        .padding(.top, Kit.pick(9, pad: 6, mac: 3))
        .padding(.leading, Kit.pick(11, pad: 8, mac: 6))
        .padding(.trailing, corner == nil ? Kit.pick(11, pad: 8, mac: 6) : Kit.pick(48, pad: 44, mac: 36))
        .padding(.bottom, Kit.pick(14, pad: 12, mac: 11))
        .frame(maxWidth: .infinity, alignment: .leading)
        .overlay(alignment: .trailingFirstTextBaseline) {
            if let corner {
                let middle = !reason.isEmpty || asked ? Kit.pick(4.7, pad: 4.7, mac: 4.3) : Kit.pick(7.2, pad: 6.6, mac: 5.4)
                CornerButton(corner: corner).alignmentGuide(.firstTextBaseline) { $0[VerticalAlignment.center] + middle }
            }
        }
    }

    private var from: some View {
        HStack(spacing: Kit.pick(8, pad: 8, mac: 7)) {
            if let look { Face(look, size: Kit.pick(26, pad: 26, mac: 20)) }
            Group {
                if let opens {
                    Button(who, action: opens).buttonStyle(.press).accessibilityIdentifier("item-from")
                } else {
                    Text(who)
                }
            }
            .lineLimit(1)
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity, alignment: .leading)
            if !step.isEmpty { Text(step).monospacedDigit().foregroundStyle(Theme.text3).accessibilityIdentifier("question-step") }
            if !at.isEmpty { Text(at).monospacedDigit().foregroundStyle(Theme.text3) }
        }
        .font(.drawn(Kit.pick(13, pad: 13, mac: 12), .semibold))
    }
}

private struct CornerButton: View {
    let corner: Corner

    var body: some View {
        let side: CGFloat = Kit.pick(32, pad: 32, mac: 26)
        Button(action: corner.action) {
            Image(systemName: corner.icon)
                .font(.drawn(Kit.pick(13, pad: 13, mac: 11), .bold))
                .foregroundStyle(Theme.text2)
                .frame(width: side, height: side)
                .contentShape(Circle().inset(by: -6))
        }
        .buttonStyle(.press)
        .help(corner.label)
        .accessibilityLabel(corner.label)
        .accessibilityIdentifier(corner.id)
    }
}

struct AskChoice {
    let label: String
    var detail = ""
    var on = false
}

struct AskChoices: View {
    @Environment(\.isEnabled) private var enabled
    let options: [AskChoice]
    let main: Int
    var multi = false
    var keys = false
    let pick: (Int) -> Void

    var body: some View {
        ChoiceGrid {
            ForEach(Array(options.enumerated()), id: \.offset) { i, option in
                Button {
                    pick(i)
                } label: {
                    label(option, i)
                }
                .buttonStyle(.press)
                .accessibilityAddTraits(multi && option.on ? .isSelected : [])
                .accessibilityIdentifier("question-option")
            }
        }
        .opacity(enabled ? 1 : 0.45)
        .animation(.fade, value: enabled)
    }

    private func label(_ option: AskChoice, _ i: Int) -> some View {
        let lit = multi ? option.on : i == main
        let ink = lit ? Theme.onAccent : Theme.text
        return HStack(alignment: option.detail.isEmpty ? .center : .top, spacing: 10) {
            VStack(alignment: .leading, spacing: 0) {
                Text(verbatim: option.label).words(.strong)
                if !option.detail.isEmpty {
                    Text(verbatim: option.detail).words(.sub).foregroundStyle(lit ? Theme.onAccent.opacity(0.7) : Theme.text2)
                }
            }
            .multilineTextAlignment(.leading)
            .fixedSize(horizontal: false, vertical: true)
            .modifier(StandsStill(cuts: true))
            .frame(maxWidth: .infinity, alignment: .leading)
            if multi, option.on {
                Image(systemName: "checkmark").font(.drawn(13, .bold)).accessibilityHidden(true)
            } else if keys, Kit.pointer, i < 9 {
                AskHint("\(i + 1)")
            }
        }
        .foregroundStyle(ink)
        .padding(.horizontal, Kit.pick(20, pad: 18, mac: 14))
        .padding(.vertical, Kit.pick(8, pad: 8, mac: option.detail.isEmpty ? 5 : 7))
        .frame(maxWidth: .infinity, minHeight: CGFloat(Kit.pick(58, pad: 52, mac: 28)).grown, maxHeight: .infinity, alignment: .leading)
        .background(lit ? Theme.accent : Theme.fill, in: Theme.rounded(Kit.pick(Kit.now.radius.card, pad: 22, mac: 14)))
        .contentShape(Theme.rounded(14))
    }
}

struct AskHint: View {
    private let words: String

    init(_ words: String) {
        self.words = words
    }

    var body: some View {
        Text(words).font(.drawn(11)).tracking(0.4).opacity(0.55).accessibilityHidden(true)
    }
}

struct AskPair: View {
    var no = "Don\u{2019}t Allow"
    var yes = "Allow"
    var ids = (no: "question-option", yes: "question-option")
    var narrow = false
    var keys = false
    let pick: (Int) -> Void

    var body: some View {
        let hints = keys && Kit.pointer && !narrow
        Button {
            pick(AnswerRules.no)
        } label: {
            words(no, hints ? "\u{2318}\u{232B}" : "")
        }
        .buttonStyle(.quiet.wide)
        .modifier(PadKey(key: .delete))
        .accessibilityIdentifier(ids.no)
        Button {
            pick(AnswerRules.yes)
        } label: {
            words(yes, hints ? "\u{2318}\u{21A9}" : "")
        }
        .buttonStyle(.main.wide)
        .modifier(PadKey(key: .return))
        .accessibilityIdentifier(ids.yes)
    }

    private func words(_ label: String, _ hint: String) -> some View {
        HStack(spacing: 8) {
            Text(label)
            if !hint.isEmpty { AskHint(hint) }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(label)
    }
}

private struct PadKey: ViewModifier {
    let key: KeyEquivalent

    func body(content: Content) -> some View {
        #if os(iOS)
            content.keyboardShortcut(key, modifiers: .command)
        #else
            content
        #endif
    }
}

struct MachineLine: View {
    @Environment(Client.self) private var client
    let machine: QuestionMachineVm

    var body: some View {
        let online = client.fleet().machines.first { $0.id == machine.id }?.online ?? false
        Text("\(Text(verbatim: machine.name).bold().foregroundStyle(Theme.text)), \(online ? "online" : "offline")")
            .words(.sub)
            .foregroundStyle(Theme.text2)
            .accessibilityIdentifier("question-machine")
            .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

struct ChoiceGrid: Layout {
    private static let least: CGFloat = 150

    private func rows(_ width: CGFloat, _ subviews: Subviews) -> [Range<Int>] {
        let gap: CGFloat = 8
        let perRow = !Kit.wide || width <= 420 ? 1 : max(1, Int((width + gap) / (Self.least + gap)))
        return stride(from: 0, to: subviews.count, by: perRow).map { $0..<min($0 + perRow, subviews.count) }
    }

    private func gap(_ width: CGFloat) -> CGFloat { Kit.wide && width <= 420 ? 6 : 8 }

    private func height(_ row: Range<Int>, _ each: CGFloat, _ subviews: Subviews) -> CGFloat {
        row.map { subviews[$0].sizeThatFits(ProposedViewSize(width: each, height: nil)).height }.max() ?? 0
    }

    private func each(_ row: Range<Int>, _ width: CGFloat) -> CGFloat {
        (width - gap(width) * CGFloat(row.count - 1)) / CGFloat(max(1, row.count))
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = proposal.replacingUnspecifiedDimensions(by: CGSize(width: 320, height: 0)).width
        let rows = rows(width, subviews)
        let high = rows.reduce(0) { $0 + height($1, each($1, width), subviews) }
        return CGSize(width: width, height: high + gap(width) * CGFloat(max(0, rows.count - 1)))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for row in rows(bounds.width, subviews) {
            let wide = each(row, bounds.width)
            let high = height(row, wide, subviews)
            for (n, i) in row.enumerated() {
                let x = bounds.minX + CGFloat(n) * (wide + gap(bounds.width))
                subviews[i].place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(width: wide, height: high))
            }
            y += high + gap(bounds.width)
        }
    }
}
