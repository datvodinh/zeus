import DesignSystem
import Mochi
import SwiftUI

struct WaitLine: View {
    private let words: String

    init(_ words: String) {
        self.words = words
    }

    var body: some View {
        HStack(spacing: Kit.pick(9, pad: 8, mac: 8)) {
            Face(mood: .search, size: 28)
            Text(words)
                .words(.sub)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .contentTransition(.opacity)
        }
        .padding(.bottom, Kit.pick(2, pad: 0, mac: 0))
        .accessibilityElement(children: .combine)
    }
}
