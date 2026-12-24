import SwiftUI

struct Columns: Layout {
    enum Width: Equatable { case part(CGFloat), fixed(CGFloat) }

    let widths: [Width]
    var gap: CGFloat = 16

    private func sizes(in total: CGFloat) -> [CGFloat] {
        let fixed = widths.reduce(0) { sum, width in if case .fixed(let own) = width { sum + own } else { sum } }
        let parts = widths.reduce(0) { sum, width in if case .part(let own) = width { sum + own } else { sum } }
        let free = max(0, total - fixed - gap * CGFloat(max(0, widths.count - 1)))
        return widths.map { width in
            switch width {
            case .fixed(let own): own
            case .part(let own): parts > 0 ? free * own / parts : 0
            }
        }
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let total = proposal.replacingUnspecifiedDimensions(by: CGSize(width: 600, height: 0)).width
        let high = zip(subviews, sizes(in: total)).map { $0.sizeThatFits(ProposedViewSize(width: $1, height: nil)).height }.max() ?? 0
        return CGSize(width: total, height: max(high, proposal.height ?? 0))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var x = bounds.minX
        for (view, width) in zip(subviews, sizes(in: bounds.width)) {
            view.place(at: CGPoint(x: x, y: bounds.midY), anchor: .leading, proposal: ProposedViewSize(width: width, height: bounds.height))
            x += width + gap
        }
    }
}
