import SwiftUI

private struct Balanced: Layout {
    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let text = subviews.first else { return .zero }
        let own = text.sizeThatFits(.unspecified)
        guard let room = proposal.width, room.isFinite, room > 0, own.width > room else { return own }
        let high = text.sizeThatFits(ProposedViewSize(width: room, height: nil)).height
        var tight = room / 2
        var fits = room
        while fits - tight > 2 {
            let middle = (tight + fits) / 2
            if text.sizeThatFits(ProposedViewSize(width: middle, height: nil)).height > high + 1 { tight = middle } else { fits = middle }
        }
        return CGSize(width: fits.rounded(.up), height: high)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        subviews.first?.place(at: bounds.origin, proposal: ProposedViewSize(bounds.size))
    }
}

extension View {
    public func balanced() -> some View { Balanced { self } }
}
