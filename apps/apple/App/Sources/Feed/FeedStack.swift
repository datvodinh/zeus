import AppRules
import DesignSystem
import SwiftUI

struct FeedStack<Content: View>: View {
    private let rows: Int
    private let content: Content
    @State private var lazy: Bool

    init(rows: Int, @ViewBuilder content: () -> Content) {
        self.rows = rows
        self.content = content()
        _lazy = State(initialValue: FeedLaying.lazy(rows: rows, was: nil))
    }

    static var gap: CGFloat { Kit.pick(12, pad: 14, mac: 14) }

    var body: some View {
        let now = !Trial.on("eager") && FeedLaying.lazy(rows: rows, was: lazy)
        Group {
            if now {
                LazyVStack(alignment: .leading, spacing: Self.gap) { content }
            } else {
                VStack(alignment: .leading, spacing: Self.gap) { content }
            }
        }
        .onChange(of: now) { _, to in lazy = to }
    }
}
