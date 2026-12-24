import SwiftUI

public struct AtMost: Layout {
    private let width: CGFloat

    public init(_ width: CGFloat) {
        self.width = width
    }

    public func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let view = subviews.first else { return .zero }
        let room = min(width, proposal.width ?? width)
        let own = view.sizeThatFits(ProposedViewSize(width: nil, height: proposal.height))
        return own.width <= room ? own : view.sizeThatFits(ProposedViewSize(width: room, height: proposal.height))
    }

    public func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        subviews.first?.place(at: bounds.origin, proposal: ProposedViewSize(bounds.size))
    }
}
