import AppRules
import SwiftUI

/// The rows of a feed. On a page of the desk the stack has one width for good, and the rows have the column's (`OfColumn`).
struct FeedStack<Content: View>: View {
    @Environment(\.feedColumn) private var column
    let rows: Int
    @ViewBuilder let content: Content
    @State private var was: Bool?

    var body: some View {
        let lazy = FeedLaying.lazy(rows: rows, was: was)
        Group {
            if lazy {
                LazyVStack(alignment: .leading, spacing: FeedStand.gap) { content }
            } else {
                VStack(alignment: .leading, spacing: FeedStand.gap) { content }
            }
        }
        .frame(width: column == nil ? nil : FeedStand.widest, alignment: .leading)
        .frame(width: column?.wide, alignment: .leading)
        .onChange(of: lazy, initial: true) { _, now in was = now }
    }
}
