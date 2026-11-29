import ClientKit
import SwiftUI
import Tokens

/// A chip under a message (outputs, answers, decision options) or a repeat choice: a 36 pt capsule on the field fill,
/// lighter when chosen.
struct Chip: View {
    var title: String
    var icon = ""
    var primary = false
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 7) {
                if !icon.isEmpty { Image(systemName: icon).font(.scaled(size: Theme.mac ? 12 : 14)) }
                Text(title).lineLimit(1)
            }
            .font(.scaled(size: Theme.mac ? 13 : 15, weight: .medium))
            .padding(.horizontal, Theme.mac ? 11 : 15)
            .frame(height: Theme.mac ? 28 : 36)
            .foregroundStyle(Theme.text)
            .background(Capsule().fill(primary ? Color.white.opacity(0.2) : (Theme.mac ? Color.white.opacity(0.08) : Theme.field)))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(primary ? .isSelected : [])
    }
}

/// Chips that wrap onto more rows instead of scrolling off the edge.
struct WrapChips: Layout {
    var spacing: CGFloat = 8

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let rows = arrange(width: proposal.width ?? .infinity, subviews)
        let width = rows.map { $0.width }.max() ?? 0
        let height = rows.reduce(0) { $0 + $1.height } + spacing * CGFloat(max(0, rows.count - 1))
        return CGSize(width: proposal.width ?? width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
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

struct FlowChips<Content: View>: View {
    @ViewBuilder var content: Content

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) { content }
        }
        .scrollClipDisabled()
    }
}

/// A count badge: white with black digits, the only badge in the app (the Inbox and the sidebar's Inbox row).
struct Badge: View {
    let count: Int
    var small = false

    var body: some View {
        Text("\(count)")
            .font(.scaled(size: small ? 11 : 13, weight: .bold))
            .monospacedDigit()
            .foregroundStyle(Theme.ink)
            .padding(.horizontal, small ? 5 : 6)
            .frame(minWidth: small ? 18 : 22, minHeight: small ? 18 : 22)
            .background(Capsule().fill(Theme.needsYou))
            .contentTransition(.numericText(value: Double(count)))
            .animation(.snappy(duration: 0.25), value: count)
    }
}

/// A small blurred tag on a screen: LIVE, YOU, or what the agent is doing.
struct ScreenTag: View {
    let text: String
    var dot = false

    var body: some View {
        HStack(spacing: 5) {
            if dot { Circle().fill(Color.white).frame(width: 6, height: 6) }
            Text(text).font(.scaled(size: dot ? 11 : 12, weight: dot ? .semibold : .medium)).lineLimit(1)
        }
        .foregroundStyle(.white)
        .padding(.horizontal, dot ? 8 : 10)
        .frame(height: dot ? 22 : 26)
        .background(Capsule().fill(Color(red: 30 / 255, green: 30 / 255, blue: 32 / 255).opacity(0.6)))
        .background(.ultraThinMaterial, in: Capsule())
    }
}
