import SwiftUI

/// The end of something long, as much of it as `most`. What is above that takes no room.
struct Ending: Layout {
    let most: CGFloat

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let size = subviews.first?.sizeThatFits(proposal) else { return .zero }
        return CGSize(width: size.width, height: min(size.height, most))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let low = CGPoint(x: bounds.minX, y: bounds.maxY)
        subviews.first?.place(at: low, anchor: .bottomLeading, proposal: ProposedViewSize(width: bounds.width, height: nil))
    }

    func explicitAlignment(
        of guide: HorizontalAlignment, in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()
    ) -> CGFloat? { nil }

    func explicitAlignment(
        of guide: VerticalAlignment, in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()
    ) -> CGFloat? { nil }
}

/// Where a row that comes in shows while it is `off` its place: above the line it comes out from, and of a long one only
/// the end, so that the rest of it does not lie over what stood there.
struct Slot: Shape {
    let most: CGFloat
    let shows: Double
    var off: CGFloat = 0

    func path(in rect: CGRect) -> Path {
        let far: CGFloat = 10_000
        let top = rect.height > most ? rect.maxY - most + off : rect.minY - far
        let low = rect.maxY + min(CGFloat(shows), far)
        return Path(CGRect(x: rect.minX - far, y: top, width: rect.width + 2 * far, height: max(0, low - top)))
    }
}
