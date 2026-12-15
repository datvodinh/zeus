import AppRules
import SwiftUI

/// A feed's rows in one column: laid out whole while the feed is short, lazily once it is long (`FeedLaying`).
struct FeedStack<Content: View>: View {
    let rows: Int
    @ViewBuilder var content: Content
    @State private var lazy: Bool

    init(rows: Int, @ViewBuilder content: () -> Content) {
        self.rows = rows
        self.content = content()
        _lazy = State(initialValue: FeedLaying.lazy(rows: rows, was: nil))
    }

    var body: some View {
        // Read from the rows of this pass, not the one before: a feed that opens empty and fills with two thousand
        // rows must never draw them all once.
        let now = FeedLaying.lazy(rows: rows, was: lazy)
        Group {
            if now {
                LazyVStack(alignment: .leading, spacing: 12) { content }
            } else {
                VStack(alignment: .leading, spacing: 12) { content }
            }
        }
        .onChange(of: now) { _, to in lazy = to }
    }
}
