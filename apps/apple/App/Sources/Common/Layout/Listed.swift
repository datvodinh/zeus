import AppRules
import DesignSystem
import SwiftUI

struct Listed<Content: View>: View {
    @Environment(\.ground) private var ground
    var spacing: CGFloat = 0
    var most: CGFloat = 760
    var low: CGFloat = 40
    @ViewBuilder let content: Content

    /// A row brings some of this room itself, a head does not. On a Mac the line under the bar is a part of it.
    static var top: CGFloat { Kit.wide ? Kit.paneTop - RowSpace.high - (Kit.pointer ? Seam.wide : 0) : 2 }

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: spacing) { content }
                .padding(.horizontal, Kit.wide ? Kit.tileEdge : 0)
                .padding(.top, Self.top)
                .padding(.bottom, low)
                .frame(maxWidth: Kit.wide && ground != .pane ? most : .infinity)
                .frame(maxWidth: .infinity)
        }
        .screen()
    }
}

struct ListHead: View {
    /// With the room a list keeps free above its first head and below its last line.
    static var sizes: ThreadGroup.Heights {
        let words = Double(role.line + below)
        let first = Double(Listed<EmptyView>.top + above(first: true)) + 12
        return ThreadGroup.Heights(first: first + words, head: Double(above(first: false)) + words, more: Kit.pick(44, pad: 40, mac: 30))
    }

    private static var role: Role { Kit.wide ? .sub : .label }
    private static var below: CGFloat { Kit.wide ? RowSpace.high : 6 }

    /// What stands over it: the end of the row before, or the top of its list.
    private static func above(first: Bool) -> CGFloat {
        if Kit.wide { return first ? RowSpace.high : Kit.pick(22, pad: 18, mac: 17) }
        return first ? 8 : 22
    }

    private let words: String
    private let count: Int
    private let first: Bool

    init(_ words: String, count: Int = 0, first: Bool = false) {
        self.words = words
        self.count = count
        self.first = first
    }

    var body: some View {
        HStack(spacing: 6) {
            Text(words).foregroundStyle(count > 0 ? Theme.text2 : Theme.text3)
            if count > 0 {
                Text(verbatim: "\(count)").monospacedDigit().foregroundStyle(Theme.text3).contentTransition(.numericText(value: Double(count)))
            }
        }
        .words(Self.role, .semibold)
        .padding(.horizontal, RowSpace.side)
        .padding(.top, Self.above(first: first))
        .padding(.bottom, Self.below)
        .geometryGroup()
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isHeader)
    }
}

struct More: View {
    private let count: Int
    /// Whether the rows above it begin with one.
    private let icons: Bool
    private let show: () -> Void

    init(_ count: Int, icons: Bool = false, show: @escaping () -> Void) {
        self.count = count
        self.icons = icons
        self.show = show
    }

    var body: some View {
        Button {
            withAnimation(.settle, show)
        } label: {
            Text(verbatim: "\(count) more")
                .words(.sub)
                .monospacedDigit()
                .foregroundStyle(Theme.text2)
                .padding(.leading, RowSpace.side + (icons || !Kit.wide ? RowIcon.wide + RowIcon.gap : 0))
                .frame(maxWidth: .infinity, minHeight: Kit.pick(44, pad: 40, mac: 30), alignment: .leading)
        }
        .buttonStyle(.row(Kit.wide ? Kit.now.radius.row : 0))
    }
}
