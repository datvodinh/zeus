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
        // It is laid out on whole pixels. With the last part of a point gone, its words would be cut.
        if own.width <= room { return CGSize(width: min(own.width.rounded(.up), room), height: own.height) }
        let cut = view.sizeThatFits(ProposedViewSize(width: room, height: proposal.height))
        return CGSize(width: max(cut.width, min(cut.width.rounded(.up), room)), height: cut.height)
    }

    public func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        subviews.first?.place(at: bounds.origin, proposal: ProposedViewSize(bounds.size))
    }
}
