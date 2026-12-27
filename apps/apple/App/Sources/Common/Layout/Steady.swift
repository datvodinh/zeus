import SwiftUI

extension View {
    /// Takes the room it is given. How large its content is, and where that wants to be, is asked from outside at each step of
    /// an animation or of an edge, and answered here without looking through it.
    @ViewBuilder func steady() -> some View {
        #if os(macOS)
            if without("flex") { frame(minWidth: 0, maxWidth: .infinity, minHeight: 0, maxHeight: .infinity) } else { Steady { self } }
        #else
            Steady { self }
        #endif
    }
}

private struct Steady: Layout {
    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize { proposal.replacingUnspecifiedDimensions() }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        for one in subviews { one.place(at: CGPoint(x: bounds.midX, y: bounds.midY), anchor: .center, proposal: ProposedViewSize(bounds.size)) }
    }

    func explicitAlignment(of guide: HorizontalAlignment, in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGFloat? { nil }

    func explicitAlignment(of guide: VerticalAlignment, in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGFloat? { nil }
}
