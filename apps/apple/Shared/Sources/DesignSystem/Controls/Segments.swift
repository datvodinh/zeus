import SwiftUI

public enum SegmentPlace: Sendable {
    /// `tabs` are the titles of a page or of the pane: on a Mac plain words, on an iPad glass.
    case bar, top, sheet, tabs

    /// Half of what stands between two plain words. A press reaches that much farther than they show.
    public static let reach: CGFloat = 9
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
        EvenRow(even: place != .tabs, fills: place == .top || place == .sheet) {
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
                .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .background {
            if on, !plain { Capsule().fill(Theme.lens).matchedGeometryEffect(id: "lens", in: space) }
        }
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("\(id)-\(option.label.lowercased())")
    }

    private var font: Role { plain ? .name : place == .tabs ? .body : Kit.pick(.sub, pad: .body, mac: .body) }

    private var inset: CGFloat { plain ? 0 : place == .tabs ? 4 : Kit.pick(4, pad: 4, mac: 3) }

    private var high: CGFloat { place == .tabs ? Kit.pick(44, pad: 44, mac: 28) : Kit.pick(44, pad: 44, mac: 32) }

    private var side: CGFloat {
        switch place {
        case .top, .sheet: 4
        case .bar: 18
        case .tabs: plain ? SegmentPlace.reach : tight ? 7 : 14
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

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let ideal = subviews.map { $0.sizeThatFits(.unspecified) }
        let high = proposal.height ?? ideal.map(\.height).max() ?? 0
        let wide = even ? (ideal.map(\.width).max() ?? 0) * CGFloat(subviews.count) : ideal.map(\.width).reduce(0, +)
        guard let given = proposal.width, given.isFinite else { return CGSize(width: wide, height: high) }
        return CGSize(width: fills ? given : min(given, wide), height: high)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let ideal = subviews.map { $0.sizeThatFits(.unspecified).width }
        let total = max(1, ideal.reduce(0, +))
        var x = bounds.minX
        for (view, own) in zip(subviews, ideal) {
            let width = even ? bounds.width / CGFloat(subviews.count) : own * bounds.width / total
            view.place(at: CGPoint(x: x, y: bounds.minY), proposal: ProposedViewSize(width: width, height: bounds.height))
            x += width
        }
    }
}
