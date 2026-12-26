import SwiftUI

enum BarPart: Sendable {
    case plus, words, model, ends
}

private struct BarPartKey: LayoutValueKey {
    static let defaultValue = BarPart.words
}

extension View {
    func part(_ part: BarPart) -> some View { layoutValue(key: BarPartKey.self, value: part) }
}

struct BarLayout: Layout {
    let tall: Bool

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        plan(proposal.width ?? 320, subviews).size
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        for (i, frame) in plan(bounds.width, subviews).frames {
            subviews[i].place(at: CGPoint(x: bounds.minX + frame.minX, y: bounds.minY + frame.minY), proposal: ProposedViewSize(frame.size))
        }
    }

    private func plan(_ width: CGFloat, _ subviews: Subviews) -> (size: CGSize, frames: [Int: CGRect]) {
        var at: [BarPart: Int] = [:]
        for (i, view) in subviews.enumerated() { at[view[BarPartKey.self]] = i }
        let plus = at[.plus].map { subviews[$0].sizeThatFits(.unspecified) } ?? .zero
        let ends = at[.ends].map { subviews[$0].sizeThatFits(.unspecified) } ?? .zero
        let lead: CGFloat = tall ? 13 : plus.width > 0 ? plus.width + 6 : 15
        let room = max(0, width - lead - (tall ? 13 : ends.width + 6))
        let words = at[.words].map { subviews[$0].sizeThatFits(ProposedViewSize(width: room, height: nil)).height } ?? 0
        let row = max(plus.height, ends.height)
        let high = tall ? words + row : max(words, row)
        var frames: [Int: CGRect] = [:]
        if let i = at[.words] { frames[i] = CGRect(x: lead, y: tall ? 0 : high - words, width: room, height: words) }
        if let i = at[.plus] { frames[i] = CGRect(x: 0, y: high - plus.height, width: plus.width, height: plus.height) }
        if let i = at[.ends] { frames[i] = CGRect(x: width - ends.width, y: high - ends.height, width: ends.width, height: ends.height) }
        if let i = at[.model] {
            let from: CGFloat = plus.width > 0 ? plus.width + 2 : 4
            let size = subviews[i].sizeThatFits(ProposedViewSize(width: max(0, width - from - ends.width - 6), height: nil))
            frames[i] = CGRect(x: from, y: high - (row + size.height) / 2, width: size.width, height: size.height)
        }
        return (CGSize(width: width, height: high), frames)
    }
}
