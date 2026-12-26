import AppRules
import SwiftUI

/// Under a feed, as high as the feed is at least (`FeedLaying.least`). It gets lower only on a page that stands still on
/// screen: while a page opens or closes, the system leaves a feed that got lower past its end for a few frames.
struct FeedFloor: View {
    private struct Shown: Equatable {
        let page: CGFloat
        let here: Bool
    }

    let stand: FeedStand
    @State private var page: CGFloat = 0
    @State private var least: CGFloat = 0
    @State private var here = false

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
        .modifier(Arrived(here: $here))
        .task(id: Shown(page: page, here: here)) {
            guard here else { return }
            repeat {
                try? await Task.sleep(for: .milliseconds(FeedLaying.quietMs))
                if Task.isCancelled { return }
            } while stand.moving
            turns(page, rests: true)
        }
    }

    private func turns(_ page: CGFloat, rests: Bool) {
        let now = FeedLaying.least(was: least, page: page, keyboard: Keyboard.high, rests: rests)
        if now != least { least = now }
        stand.least = now
    }
}
