import SwiftUI
import Tokens

/// A chip under a message (outputs, answers, decision options) or a repeat choice: a 36 pt capsule on the field fill,
/// lighter when chosen.
public struct Chip: View {
    public var title: String
    public var icon = ""
    public var primary = false
    /// It opens something (a file, a link) instead of choosing: the white pill with a hairline of anything that opens.
    public var opens = false
    public var action: () -> Void

    public init(title: String, icon: String = "", primary: Bool = false, opens: Bool = false, action: @escaping () -> Void) {
        self.title = title
        self.icon = icon
        self.primary = primary
        self.opens = opens
        self.action = action
    }

    public var body: some View {
        Button(action: action) {
            HStack(spacing: 7) {
                if !icon.isEmpty { Image(systemName: icon).font(.scaled(size: Theme.mac ? 12 : 14)).accessibilityHidden(true) }
                Text(title).lineLimit(1)
            }
            .font(.scaled(size: Theme.mac ? 13 : 15, weight: .medium))
            .padding(.horizontal, Theme.mac ? 11 : 15)
            .frame(height: Theme.mac ? 28 : 36)
            .foregroundStyle(Theme.text)
            .background(Capsule().fill(fill))
            .overlay(Capsule().strokeBorder(opens ? Theme.sep : .clear, lineWidth: 1))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(primary ? .isSelected : [])
    }

    private var fill: Color {
        if opens { return Theme.bg }
        if primary { return Theme.overlay(0.2) }
        return Theme.mac ? Theme.overlay(0.08) : Theme.field
    }
}

/// Chips that wrap onto more rows instead of scrolling off the edge.
public struct WrapChips: Layout {
    public var spacing: CGFloat = 8

    public init(spacing: CGFloat = 8) {
        self.spacing = spacing
    }

    public func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let rows = arrange(width: proposal.width ?? .infinity, subviews)
        let width = rows.map { $0.width }.max() ?? 0
        let height = rows.reduce(0) { $0 + $1.height } + spacing * CGFloat(max(0, rows.count - 1))
        return CGSize(width: proposal.width ?? width, height: height)
    }

    public func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for row in arrange(width: bounds.width, subviews) {
            var x = bounds.minX
            for i in row.items {
                let size = subviews[i].sizeThatFits(.unspecified)
                subviews[i].place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(size))
                x += size.width + spacing
            }
            y += row.height + spacing
        }
    }

    private struct Row {
        var items: [Int] = []
        var width: CGFloat = 0
        var height: CGFloat = 0
    }

    private func arrange(width: CGFloat, _ subviews: Subviews) -> [Row] {
        var rows: [Row] = []
        var row = Row()
        for (i, v) in subviews.enumerated() {
            let size = v.sizeThatFits(.unspecified)
            if !row.items.isEmpty, row.width + spacing + size.width > width {
                rows.append(row)
                row = Row()
            }
            row.width += (row.items.isEmpty ? 0 : spacing) + size.width
            row.height = max(row.height, size.height)
            row.items.append(i)
        }
        if !row.items.isEmpty { rows.append(row) }
        return rows
    }
}

public struct FlowChips<Content: View>: View {
    @ViewBuilder public var content: Content

    public init(@ViewBuilder content: () -> Content) {
        self.content = content()
    }

    public var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) { content }
        }
        .scrollClipDisabled()
    }
}

/// A count badge: white with black digits, the only badge in the app (the Inbox and the sidebar's Inbox row).
public struct Badge: View {
    public let count: Int
    public var small = false

    public init(count: Int, small: Bool = false) {
        self.count = count
        self.small = small
    }

    public var body: some View {
        Text("\(count)")
            .font(.scaled(size: small ? 11 : 13, weight: .bold))
            .monospacedDigit()
            .foregroundStyle(Theme.onAccent)
            .padding(.horizontal, small ? 5 : 6)
            .frame(minWidth: small ? 18 : 22, minHeight: small ? 18 : 22)
            .background(Capsule().fill(Theme.accent))
            .contentTransition(.numericText(value: Double(count)))
            .animation(.snappy(duration: 0.25), value: count)
    }
}

/// A small blurred tag on a screen: LIVE, YOU, or what the agent is doing.
public struct ScreenTag: View {
    public let text: String
    public var dot = false

    public init(text: String, dot: Bool = false) {
        self.text = text
        self.dot = dot
    }

    public var body: some View {
        HStack(spacing: 5) {
            if dot { Circle().fill(Theme.onPicture).frame(width: 6, height: 6) }
            Text(text).font(.scaled(size: dot ? 11 : 12, weight: dot ? .semibold : .medium)).lineLimit(1)
        }
        .foregroundStyle(Theme.onPicture)
        .padding(.horizontal, dot ? 8 : 10)
        .frame(height: dot ? 22 : 26)
        .background(Capsule().fill(Theme.pictureScrim))
        .background(.ultraThinMaterial, in: Capsule())
        // On a picture in both modes: a light material under the scrim would gray the white words.
        .alwaysDark()
    }
}
