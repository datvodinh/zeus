import AppRules
import SwiftUI

struct FeedStack<Content: View>: View {
    let rows: Int
    @ViewBuilder let content: Content
    @State private var was: Bool?

    var body: some View {
        let lazy = !without("lazy") && !without("one-tree") && FeedLaying.lazy(rows: rows, was: was)
        Group {
            if lazy {
                LazyVStack(alignment: .leading, spacing: FeedStand.gap) { content }
            } else {
                VStack(alignment: .leading, spacing: FeedStand.gap) { content }
            }
        }
        .onChange(of: lazy, initial: true) { _, now in was = now }
    }
}
