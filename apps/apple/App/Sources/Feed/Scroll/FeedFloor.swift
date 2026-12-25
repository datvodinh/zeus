import AppRules
import SwiftUI

/// Under a feed, as high as the feed is at least (`FeedLaying.least`).
struct FeedFloor: View {
    @State private var page: CGFloat = 0
    @State private var least: CGFloat = 0

    var body: some View {
        ZStack {
            Color.clear
                .containerRelativeFrame(.vertical)
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    page = $0
                    turns($0, rests: least == 0)
                }
            Color.clear.frame(height: least)
        }
        .transaction { $0.animation = nil }
        .task(id: page) {
            try? await Task.sleep(for: .milliseconds(FeedLaying.quietMs))
            if !Task.isCancelled { turns(page, rests: true) }
        }
    }

    private func turns(_ page: CGFloat, rests: Bool) {
        let now = FeedLaying.least(was: least, page: page, keyboard: Keyboard.high, rests: rests)
        if now != least { least = now }
    }
}
