import SwiftUI

/// A bubble's column: as wide as its widest part would like to be and never wider than what it is offered, and every
/// part then gets that whole width. So a label on top reaches the bubble's far edge without making the bubble wider
/// than its words, which a stack cannot do: a part that stretches would stretch the stack with it.
struct HugColumn: Layout {
    var spacing: CGFloat = 4

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let liked = subviews.map { $0.sizeThatFits(.unspecified).width }.max() ?? 0
        let width = min(liked, proposal.width ?? liked)
        let row = ProposedViewSize(width: width, height: nil)
        let heights = subviews.reduce(CGFloat.zero) { $0 + $1.sizeThatFits(row).height }
        return CGSize(width: width, height: heights + spacing * CGFloat(max(0, subviews.count - 1)))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let row = ProposedViewSize(width: bounds.width, height: nil)
        var y = bounds.minY
        for part in subviews {
            part.place(at: CGPoint(x: bounds.minX, y: y), anchor: .topLeading, proposal: row)
            y += part.sizeThatFits(row).height + spacing
        }
    }
}
