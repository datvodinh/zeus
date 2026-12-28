import SwiftUI

public enum SegmentPlace: Sendable {
    /// `tabs` are the titles of a page or of the pane, as wide as their words.
    case bar, top, sheet, tabs
}

public struct Segments<Value: Hashable>: View {
    private let id: String
    private let options: [(value: Value, label: String)]
    @Binding private var selection: Value
    private let place: SegmentPlace
    private let tight: Bool
    @Namespace private var space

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
        EvenRow(even: place != .tabs, fills: place == .top || place == .sheet) {
            ForEach(options, id: \.value) { option in segment(option) }
        }
        .padding(inset)
        .frame(height: place == .bar ? high : high.grown)
        .modifier(SegmentGround(place: place))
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
                .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .background { if on { Capsule().fill(Theme.lens).matchedGeometryEffect(id: "lens", in: space) } }
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("\(id)-\(option.label.lowercased())")
    }

    private var font: Role { place == .tabs ? .body : Kit.pick(.sub, pad: .body, mac: .body) }

    private var inset: CGFloat { Kit.pick(4, pad: 4, mac: 3) }

    private var high: CGFloat { Kit.pick(44, pad: 44, mac: place == .tabs ? 28 : 32) }

    private var side: CGFloat {
        switch place {
        case .top, .sheet: 4
        case .bar: 18
        case .tabs: tight ? 7 : Kit.pick(14, pad: 14, mac: 12)
        }
    }
}

private struct SegmentGround: ViewModifier {
    let place: SegmentPlace

    func body(content: Content) -> some View {
        switch place {
        case .sheet: content.background(Theme.well, in: .capsule)
        case .top, .tabs: content.floats(in: .capsule)
        case .bar: content.glassEffect(.regular, in: .capsule)
        }
    }
}

struct EvenRow: Layout {
    let even: Bool
    let fills: Bool

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let (ideal, count) = (widths(subviews), CGFloat(subviews.count))
        let high = proposal.height ?? subviews.map { $0.sizeThatFits(.unspecified).height }.max() ?? 0
        let wide = even ? (ideal.max() ?? 0) * count : ideal.reduce(0, +)
        guard let given = proposal.width, given.isFinite else { return CGSize(width: wide, height: high) }
        return CGSize(width: fills ? given : min(given, wide), height: high)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let ideal = widths(subviews)
        let total = max(1, ideal.reduce(0, +))
        var x = bounds.minX
        for (view, own) in zip(subviews, ideal) {
            let width = even ? bounds.width / CGFloat(subviews.count) : own * bounds.width / total
            view.place(at: CGPoint(x: x, y: bounds.minY), proposal: ProposedViewSize(width: width, height: bounds.height))
            x += width
        }
    }

    private func widths(_ subviews: Subviews) -> [CGFloat] { subviews.map { $0.sizeThatFits(.unspecified).width } }
}
