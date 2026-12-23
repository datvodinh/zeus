import DesignSystem
import SwiftUI

struct Theirs<Content: View>: View {
    @Environment(\.ground) private var ground
    @ViewBuilder let content: Content

    var body: some View {
        Sided(.leading, less: Kit.wide && ground != .pane ? 118 : 0) { content }
    }
}

struct Sided: Layout {
    private let edge: HorizontalEdge
    private let most: CGFloat
    private let part: CGFloat
    private let less: CGFloat

    init(_ edge: HorizontalEdge, most: CGFloat = .infinity, part: CGFloat = 1, less: CGFloat = 0) {
        self.edge = edge
        self.most = most
        self.part = part
        self.less = less
    }

    private func room(_ width: CGFloat) -> CGFloat { max(0, min(most, width * part - less)) }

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
