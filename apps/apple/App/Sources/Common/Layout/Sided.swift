import DesignSystem
import SwiftUI

struct Sided: Layout {
    private let edge: HorizontalEdge
    private let most: CGFloat
    private let part: CGFloat
    /// What it takes its part of, where that is not all the room it has.
    private let lines: CGFloat?

    init(_ edge: HorizontalEdge, most: CGFloat = .infinity, part: CGFloat = 1, lines: CGFloat? = nil) {
        self.edge = edge
        self.most = most
        self.part = part
        self.lines = lines
    }

    private func room(_ width: CGFloat) -> CGFloat { min(most, (lines ?? width) * part) }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let view = subviews.first else { return .zero }
        guard let width = proposal.width, width.isFinite else { return view.sizeThatFits(proposal) }
        return CGSize(width: width, height: view.sizeThatFits(ProposedViewSize(width: room(width), height: nil)).height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard let view = subviews.first else { return }
        let given = ProposedViewSize(width: room(bounds.width), height: nil)
        let x = edge == .leading ? bounds.minX : bounds.maxX - view.sizeThatFits(given).width
        view.place(at: CGPoint(x: x, y: bounds.minY), proposal: given)
    }
}

/// What stands on one side of a feed, and no wider than a part of its lines.
struct OnSide<Content: View>: View {
    @Environment(\.feedColumn) private var column
    var edge = HorizontalEdge.trailing
    var most: CGFloat = .infinity
    var part: CGFloat = 1
    @ViewBuilder let content: Content

    var body: some View { Sided(edge, most: most, part: part, lines: column?.lines) { content } }
}

/// Your side of a feed, for what is as wide as one of your messages.
struct YourSide<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View { OnSide(most: Kit.wide ? .infinity : 312, part: Kit.wide ? 0.72 : 0.88) { content } }
}
