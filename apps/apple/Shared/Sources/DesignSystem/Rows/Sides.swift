import SwiftUI

struct Sides: Layout {
    let gap: CGFloat
    let stacks: Bool

    private struct Plan {
        var left: CGSize
        var right: CGSize
        var under = false
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let plan = plan(proposal.width, subviews) else { return .zero }
        let ideal = plan.left.width + (plan.right.width > 0 ? gap + plan.right.width : 0)
        let width = proposal.width.flatMap { $0.isFinite ? $0 : nil } ?? ideal
        return CGSize(width: width, height: plan.under ? plan.left.height + plan.right.height : max(plan.left.height, plan.right.height))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard let left = subviews.first, let plan = plan(bounds.width, subviews) else { return }
        let given = ProposedViewSize(plan.left)
        if plan.under {
            left.place(at: bounds.origin, proposal: given)
            subviews.last?.place(at: CGPoint(x: bounds.minX, y: bounds.maxY), anchor: .bottomLeading, proposal: ProposedViewSize(plan.right))
            return
        }
        left.place(at: CGPoint(x: bounds.minX, y: bounds.midY), anchor: .leading, proposal: given)
        if subviews.count > 1 {
            subviews.last?.place(at: CGPoint(x: bounds.maxX, y: bounds.midY), anchor: .trailing, proposal: ProposedViewSize(plan.right))
        }
    }

    private func plan(_ width: CGFloat?, _ subviews: Subviews) -> Plan? {
        guard let left = subviews.first else { return nil }
        let words = left.sizeThatFits(.unspecified).width
        guard let right = subviews.count > 1 ? subviews.last : nil else {
            return Plan(left: left.sizeThatFits(ProposedViewSize(width: width, height: nil)), right: .zero)
        }
        let value = right.sizeThatFits(.unspecified).width
        if value == 0 { return Plan(left: left.sizeThatFits(ProposedViewSize(width: width, height: nil)), right: .zero) }
        guard let width, width.isFinite else {
            return Plan(left: left.sizeThatFits(.unspecified), right: right.sizeThatFits(.unspecified))
        }
        let least = min(value, width * 0.35)
        if stacks, words + gap + value > width, value > least {
            return Plan(
                left: left.sizeThatFits(ProposedViewSize(width: width, height: nil)),
                right: right.sizeThatFits(ProposedViewSize(width: width, height: nil)), under: true)
        }
        let given = min(value, max(least, width - gap - words))
        return Plan(
            left: left.sizeThatFits(ProposedViewSize(width: max(0, width - gap - given), height: nil)),
            right: right.sizeThatFits(ProposedViewSize(width: given, height: nil)))
    }
}
