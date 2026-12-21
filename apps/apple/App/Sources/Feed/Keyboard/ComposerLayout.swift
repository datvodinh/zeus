import SwiftUI

/// A part of the input bar, so the bar's layout knows which is which whatever is missing.
enum BarPart: Sendable {
    case plus, field, capsule, mic, send
}

private struct BarPartKey: LayoutValueKey {
    static let defaultValue = BarPart.field
}

extension View {
    func barPart(_ part: BarPart) -> some View { layoutValue(key: BarPartKey.self, value: part) }
}

/// The input bar's two shapes as one layout (design system 69): one row at rest; while you write on iPhone, and always
/// on the Mac, the words take the first row and the buttons the second. Each button is the same view in both, so it
/// slides to its new place and is never swapped for a copy.
struct ComposerLayout: Layout {
    var tall: Bool
    var capsuleTrails = false
    var gap: CGFloat = 8
    var rows: CGFloat = 6

    private struct Plan {
        var size = CGSize.zero
        var frames: [Int: CGRect] = [:]
    }

    /// What the bar holds: where each part is among the subviews, and the buttons' own sizes.
    private struct Parts {
        var index: [BarPart: Int] = [:]
        var own: [BarPart: CGSize] = [:]
        var fixed: CGFloat { own.values.reduce(0) { $0 + $1.width } }
        var buttons: CGFloat { own.values.map(\.height).max() ?? 0 }
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        plan(width: proposal.width, subviews).size
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let made = plan(width: bounds.width, subviews)
        for (i, part) in subviews.enumerated() {
            guard let frame = made.frames[i] else { continue }
            let at = CGPoint(x: bounds.minX + frame.minX, y: bounds.minY + frame.minY)
            part.place(at: at, anchor: .topLeading, proposal: ProposedViewSize(frame.size))
        }
    }

    private func plan(width: CGFloat?, _ subviews: Subviews) -> Plan {
        var parts = Parts()
        for (i, part) in subviews.enumerated() { parts.index[part[BarPartKey.self]] = i }
        for part in [BarPart.plus, .capsule, .mic, .send] {
            if let i = parts.index[part] { parts.own[part] = subviews[i].sizeThatFits(.unspecified) }
        }
        let width = width ?? parts.fixed + gap * CGFloat(parts.own.count) + 160
        return tall ? two(width, parts, subviews) : one(width, parts, subviews)
    }

    /// One row, the buttons on the words' last line.
    private func one(_ width: CGFloat, _ parts: Parts, _ subviews: Subviews) -> Plan {
        var plan = Plan()
        let field = max(0, width - parts.fixed - gap * CGFloat(parts.own.count))
        let words = parts.index[.field].map { subviews[$0].sizeThatFits(ProposedViewSize(width: field, height: nil)).height } ?? 0
        let height = max(words, parts.buttons)
        var x: CGFloat = 0
        for part in [BarPart.plus, .field, .capsule, .mic, .send] {
            guard let i = parts.index[part] else { continue }
            let size = part == .field ? CGSize(width: field, height: words) : parts.own[part] ?? .zero
            plan.frames[i] = CGRect(x: x, y: height - size.height, width: size.width, height: size.height)
            x += size.width + gap
        }
        plan.size = CGSize(width: width, height: height)
        return plan
    }

    /// Two rows: the words, then + and the capsule at the start and the mic and Send at the end. The capsule has
    /// the room between them, so a model's name is cut only when the row is full.
    private func two(_ width: CGFloat, _ parts: Parts, _ subviews: Subviews) -> Plan {
        var plan = Plan()
        let own = parts.own
        let buttons = parts.buttons
        let words = parts.index[.field].map { subviews[$0].sizeThatFits(ProposedViewSize(width: width, height: nil)).height } ?? 0
        if let i = parts.index[.field] { plan.frames[i] = CGRect(x: 0, y: 0, width: width, height: words) }
        let top = words + rows
        func put(_ part: BarPart, x: CGFloat, width w: CGFloat? = nil) {
            guard let i = parts.index[part], let size = own[part] else { return }
            plan.frames[i] = CGRect(x: x, y: top + (buttons - size.height) / 2, width: w ?? size.width, height: size.height)
        }
        let plus = own[.plus].map { $0.width + gap } ?? 0
        let send = own[.send]?.width ?? 0
        let mic = own[.mic].map { $0.width + gap } ?? 0
        put(.plus, x: 0)
        put(.send, x: width - send)
        put(.mic, x: width - send - mic)
        let room = max(0, width - plus - send - mic - gap)
        let capsule = min(own[.capsule]?.width ?? 0, room)
        put(.capsule, x: capsuleTrails ? width - send - mic - gap - capsule : plus, width: capsule)
        plan.size = CGSize(width: width, height: top + buttons)
        return plan
    }
}
