import SwiftUI

struct Lifted: Layout {
    let low: CGFloat

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        proposal.replacingUnspecifiedDimensions()
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard let hello = subviews.first, let foot = subviews.last, subviews.count == 2 else { return }
        let under = foot.sizeThatFits(ProposedViewSize(width: bounds.width, height: nil)).height
        let room = ProposedViewSize(width: bounds.width, height: max(0, bounds.height - under))
        let space = room.height ?? 0
        let free = max(0, space - hello.sizeThatFits(room).height)
        let lift = min(max(0, low - under), free)
        hello.place(at: CGPoint(x: bounds.midX, y: bounds.minY + (space - lift) / 2), anchor: .center, proposal: room)
        foot.place(at: CGPoint(x: bounds.midX, y: bounds.maxY), anchor: .bottom, proposal: ProposedViewSize(width: bounds.width, height: under))
    }
}
