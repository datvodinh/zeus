import CoreFFI
import DesignSystem
import SwiftUI

struct Says: View {
    let m: MessageRef
    var marks: MarksVm?
    var plain = false
    var id = ""

    var body: some View {
        if plain {
            inside.modifier(StandsStill(cuts: true)).padding(.horizontal, 2).modifier(Acts(m: m, marks: marks, at: .plain)).region(id)
        } else {
            SaysCard(row: MarkdownBlocks.isRow(m.text), least: least) { inside }.modifier(Acts(m: m, marks: marks, at: .card)).region(id)
        }
        if let marks, marks.hasLine { MarkLine(marks: marks, theirs: true) }
    }

    /// What was given to it hangs at its corner, and has to have room there.
    private var least: CGFloat {
        let chips = marks?.chips.count ?? 0
        return chips > 0 ? CGFloat(chips) * 24 + 30 : 0
    }

    @ViewBuilder private var inside: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let marks, !marks.replyMessage.isEmpty { ReplyQuote(marks: marks) }
            MarkdownText(m.text)
        }
    }
}

/// The card of what is said to you. It is as wide as the chat, and one whose words fit in a `row` only as wide as they are.
struct SaysCard<Content: View>: View {
    @Environment(\.feedLines) private var lines
    var row = false
    /// More than its words shows in it.
    var opened = false
    var least: CGFloat = 0
    @ViewBuilder let content: Content

    var body: some View {
        let side: CGFloat = Kit.pick(18, pad: 16, mac: 14)
        let top: CGFloat = Kit.pick(14, pad: 10, mac: 8)
        let bottom: CGFloat = Kit.pick(15, pad: 10, mac: 8)
        Group {
            if row {
                OneRow(side: side, top: top, bottom: bottom, most: Kit.wide ? lines.map { max(0, $0 - 2 * side) } : nil, least: opened ? nil : least) {
                    content.environment(\.hugs, true).modifier(StandsStill())
                }
            } else {
                content.modifier(KeepsLines(beside: 2 * side)).padding(.horizontal, side).padding(.top, top).padding(.bottom, bottom)
            }
        }
        .environment(\.onCard, true)
        .foregroundStyle(Theme.text)
        .card(words: true)
    }
}

/// Words that may fit in one row, with the free room around them: as wide as they are then and as high as a message of
/// yours. When they do not fit, they stand like any others.
private struct OneRow: Layout {
    let side: CGFloat
    let top: CGFloat
    let bottom: CGFloat
    /// How long their lines are on a page of the desk.
    let most: CGFloat?
    /// How wide it is at least. Nil when more than its words shows in it.
    let least: CGFloat?

    private static var high: CGFloat { Kit.pick(9.5, pad: 9.5, mac: 8) }

    private struct Fit {
        let fits: Bool
        let words: CGFloat
        let card: CGFloat
    }

    private func fit(_ width: CGFloat?, _ words: LayoutSubview) -> Fit {
        let own = words.sizeThatFits(.unspecified).width.rounded(.up)
        let room = width.flatMap { $0.isFinite ? $0 : nil } ?? own + 2 * side
        let lines = most ?? max(0, room - 2 * side)
        guard let least, own <= min(lines, room - 2 * side) else { return Fit(fits: false, words: lines, card: room) }
        return Fit(fits: true, words: own, card: min(room, max(least, own + 2 * side)))
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let words = subviews.first else { return .zero }
        let fit = fit(proposal.width, words)
        let high = words.sizeThatFits(ProposedViewSize(width: fit.words, height: nil)).height
        return CGSize(width: fit.card, height: high + (fit.fits ? 2 * Self.high : top + bottom))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard let words = subviews.first else { return }
        let fit = fit(proposal.width ?? bounds.width, words)
        let at = CGPoint(x: bounds.minX + side, y: bounds.minY + (fit.fits ? Self.high : top))
        words.place(at: at, proposal: ProposedViewSize(width: fit.words, height: nil))
    }
}
