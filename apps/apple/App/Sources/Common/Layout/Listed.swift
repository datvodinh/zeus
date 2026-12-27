import AppRules
import DesignSystem
import SwiftUI

struct Listed<Content: View>: View {
    @Environment(\.ground) private var ground
    var spacing: CGFloat = 0
    var most: CGFloat = 760
    var low: CGFloat = 40
    @ViewBuilder let content: Content

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: spacing) { content }
                .padding(.horizontal, Kit.wide ? ground == .pane ? 10 : 16 : 0)
                .padding(.top, Kit.pick(2, pad: 6, mac: 6))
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
        let words = Double(Role.label.line) + 6
        let free = Kit.pick(2.0, pad: 6, mac: 6) + 12
        return ThreadGroup.Heights(
            first: free + Kit.pick(8.0, pad: 8, mac: 4) + words, head: Kit.pick(22.0, pad: 20, mac: 16) + words, more: Kit.pick(44, pad: 44, mac: 30))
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
        .words(.label)
        .padding(.horizontal, Kit.pick(16, pad: 16, mac: 12))
        .padding(.top, first ? Kit.pick(8, pad: 8, mac: 4) : Kit.pick(22, pad: 20, mac: 16))
        .padding(.bottom, 6)
        .geometryGroup()
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isHeader)
    }
}

struct More: View {
    private let count: Int
    private let show: () -> Void

    init(_ count: Int, show: @escaping () -> Void) {
        self.count = count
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
                .padding(.leading, Kit.pick(16, pad: 16, mac: 12) + RowIcon.wide + RowIcon.gap)
                .frame(maxWidth: .infinity, minHeight: Kit.pick(44, pad: 44, mac: 30), alignment: .leading)
        }
        .buttonStyle(.row(Kit.wide ? Kit.now.radius.row : 0))
    }
}
