import SwiftUI

public enum SegmentPlace: Sendable {
    /// `tabs` are the titles of a page or of the pane: on a Mac words, with a box around the one that is open, on an iPad
    /// glass.
    case bar, top, sheet, tabs
}

public struct Segments<Value: Hashable>: View {
    private let id: String
    private let options: [(value: Value, label: String)]
    @Binding private var selection: Value
    private let place: SegmentPlace
    private let tight: Bool
    @Namespace private var space

    private var plain: Bool { place == .tabs && Kit.pointer }

    public init(
        _ id: String, place: SegmentPlace = .bar, tight: Bool = false, options: [(value: Value, label: String)], selection: Binding<Value>
    ) {
        self.id = id
        self.options = options
        self.place = place
        self.tight = tight
        _selection = selection
    }

    public var body: some View {
        EvenRow(even: place != .tabs, fills: place == .top || place == .sheet, gap: plain ? 2 : 0, side: plain ? 13 : 0) {
            ForEach(options, id: \.value) { option in segment(option) }
        }
        .padding(inset)
        .frame(height: place == .bar ? high : high.grown)
        .modifier(SegmentGround(place: plain ? nil : place))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(id)
    }

    private func segment(_ option: (value: Value, label: String)) -> some View {
        let on = option.value == selection
        return Button {
            withAnimation(.travel) { selection = option.value }
        } label: {
            Text(option.label)
                .font(.role(font, .semibold))
                .foregroundStyle(on ? Theme.text : Theme.text2)
                .lineLimit(1)
                .minimumScaleFactor(0.6)
                .padding(.horizontal, side)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .contentShape(plain ? AnyShape(Theme.rounded(Kit.now.radius.row)) : AnyShape(Capsule()))
        }
        .buttonStyle(.plain)
        .background { if on { lens.matchedGeometryEffect(id: "lens", in: space) } }
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("\(id)-\(option.label.lowercased())")
    }

    @ViewBuilder private var lens: some View {
        if plain {
            let box = Theme.rounded(Kit.now.radius.row)
            box.fill(Theme.bg3).overlay { box.strokeBorder(Theme.sep, lineWidth: 1) }
        } else {
            Capsule().fill(Theme.lens)
        }
    }

    private var font: Role { plain ? .name : place == .tabs ? .body : Kit.pick(.sub, pad: .body, mac: .body) }

    private var inset: CGFloat { plain ? 0 : place == .tabs ? 4 : Kit.pick(4, pad: 4, mac: 3) }

    private var high: CGFloat { Kit.pick(44, pad: 44, mac: 32) }

    private var side: CGFloat {
        switch place {
        case .top, .sheet: 4
        case .bar: 18
        case .tabs: plain ? 0 : tight ? 7 : 14
        }
    }
}

private struct SegmentGround: ViewModifier {
    let place: SegmentPlace?

    func body(content: Content) -> some View {
        switch place {
        case .sheet: content.background(Theme.well, in: .capsule)
        case .top, .tabs: content.floats(in: .capsule)
        case .bar: content.glassEffect(.regular, in: .capsule)
        case nil: content
        }
    }
}

struct EvenRow: Layout {
    let even: Bool
    let fills: Bool
    var gap: CGFloat = 0
    /// What is free at both sides of each. With less room it gives before the words do.
    var side: CGFloat = 0

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let (ideal, count) = (widths(subviews), CGFloat(subviews.count))
        let high = proposal.height ?? subviews.map { $0.sizeThatFits(.unspecified).height }.max() ?? 0
        let wide = (even ? (ideal.max() ?? 0) * count : ideal.reduce(0, +)) + gap * max(0, count - 1)
        guard let given = proposal.width, given.isFinite else { return CGSize(width: wide, height: high) }
        return CGSize(width: fills ? given : min(given, wide), height: high)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let ideal = widths(subviews)
        let (total, room) = (max(1, ideal.reduce(0, +)), max(0, bounds.width - gap * CGFloat(max(0, subviews.count - 1))))
        var x = bounds.minX
        for (view, own) in zip(subviews, ideal) {
            let width = even ? room / CGFloat(subviews.count) : own * room / total
            view.place(at: CGPoint(x: x, y: bounds.minY), proposal: ProposedViewSize(width: width, height: bounds.height))
            x += width + gap
        }
    }

    private func widths(_ subviews: Subviews) -> [CGFloat] { subviews.map { $0.sizeThatFits(.unspecified).width + 2 * side } }
}
