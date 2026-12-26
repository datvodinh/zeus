import DesignSystem
import SwiftUI

struct Reading: Equatable {
    struct Head: Equatable {
        let scale: CGFloat
        let line: CGFloat
        let weight: Font.Weight
    }

    var size: CGFloat
    var line: CGFloat
    var weight = Kit.reading
    var heads = [Head(scale: 1.24, line: 1.28, weight: .bold), Head(scale: 1.1, line: 1.32, weight: .semibold)]
    var fixed = false
    var quiet = false

    static var chat: Self { Self(size: Kit.now.chat.size, line: Kit.now.chat.line) }
    static var pane: Self { Self(size: Kit.pick(18, pad: 16, mac: 14), line: Kit.pick(25, pad: 23, mac: 21)) }

    static var paper: Self {
        Self(size: 15, line: 22, heads: [Head(scale: 25 / 15, line: 1.24, weight: .bold)], fixed: true, quiet: true)
    }

    static var document: Self {
        let body = Kit.pointer || Kit.wide ? Kit.now.chat : Kit.now.body
        let name = Kit.now.name
        return Self(
            size: body.size, line: body.line,
            heads: [
                Head(scale: name.size * 1.16 / body.size, line: 1.3, weight: .bold),
                Head(scale: name.size / body.size, line: name.line / name.size, weight: .semibold)
            ], quiet: true)
    }

    var points: CGFloat { fixed ? size : TextScale.shared.font(size) }
    var high: CGFloat { fixed ? line : (line * TextScale.shared.factor).rounded() }
}

extension EnvironmentValues {
    @Entry var reading: Reading?
    @Entry var ink = Theme.text
    @Entry var onCard = false
    @Entry var hugs = false
}

private struct Reads: ViewModifier {
    @Environment(\.reading) private var given
    @Environment(\.ink) private var ink
    let scale: CGFloat
    let weight: Font.Weight?
    let line: CGFloat?

    func body(content: Content) -> some View {
        let reading = given ?? .chat
        let points = reading.points * scale
        let leading = max(0, (line.map { ($0 * points).rounded() } ?? reading.high) - points * 1.1934)
        content
            .font(.system(size: points, weight: weight ?? reading.weight))
            .foregroundStyle(ink)
            .lineSpacing(leading)
            .padding(.vertical, leading / 2)
    }
}

extension View {
    func reads(_ weight: Font.Weight? = nil, scale: CGFloat = 1, line: CGFloat? = nil) -> some View {
        modifier(Reads(scale: scale, weight: weight, line: line))
    }
}

struct Stacked: Layout {
    let spacing: CGFloat
    var hugs = false

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = wide(proposal.width, subviews)
        let heights = subviews.map { $0.sizeThatFits(ProposedViewSize(width: width, height: nil)).height }
        return CGSize(width: width, height: heights.reduce(0, +) + spacing * CGFloat(max(0, subviews.count - 1)))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for view in subviews {
            let given = ProposedViewSize(width: bounds.width, height: nil)
            view.place(at: CGPoint(x: bounds.minX, y: y), proposal: given)
            y += view.sizeThatFits(given).height + spacing
        }
    }

    private func wide(_ room: CGFloat?, _ subviews: Subviews) -> CGFloat {
        if let room, !hugs, room.isFinite { return room }
        let own = subviews.map { $0.sizeThatFits(.unspecified).width }.max() ?? 0
        return min(own, room ?? own)
    }
}
