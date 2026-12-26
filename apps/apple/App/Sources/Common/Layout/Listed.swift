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
    let words: String

    init(_ words: String) {
        self.words = words
    }

    var body: some View {
        Text(words)
            .words(.label)
            .foregroundStyle(Theme.text3)
            .padding(.horizontal, Kit.pick(16, pad: 16, mac: 12))
            .padding(.top, Kit.pick(22, pad: 20, mac: 16))
            .padding(.bottom, 6)
            .accessibilityAddTraits(.isHeader)
    }
}
