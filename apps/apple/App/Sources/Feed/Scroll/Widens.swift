import AppRules
import DesignSystem
import SwiftUI

/// A feed whose page gets wider or narrower. Its scroll view goes on under what stands beside the page and keeps its width
/// that way: SwiftUI puts the rows of one that changes its width at a wrong place for a picture. All else changes in one
/// step and moves as one: the words have their new lines at once, and rows, bubbles and box go to their places together.
struct Widens: ViewModifier {
    @Environment(\.pageRoom) private var room
    let stand: FeedStand
    let proxy: ScrollViewProxy

    func body(content: Content) -> some View {
        if Kit.wide {
            content
                .contentMargins(.trailing, room?.under ?? 0, for: .scrollIndicators)
                .padding(.leading, -(room?.ahead ?? 0))
                .padding(.trailing, -(room?.under ?? 0))
                .transaction(value: room) { if $0.animation != nil { $0.unfolds = true } }
                .transaction(value: room?.lines) {
                    if $0.animation == nil, !$0.disablesAnimations { $0.animation = .settle }
                    $0.unfolds = true
                    stand.reads($0.animation)
                }
                .onChange(of: room?.lines) { stand.keeps(proxy) }
        } else {
            content
        }
    }
}

/// The column of a feed, in the middle of what of its page shows.
struct InPage: ViewModifier {
    @Environment(\.pageRoom) private var room
    @Environment(\.slim) private var slim

    func body(content: Content) -> some View {
        content
            .environment(\.feedColumn, room.map { FeedColumn($0, slim: slim) })
            .frame(maxWidth: .infinity)
            .padding(.leading, room?.ahead ?? 0)
            .padding(.trailing, room?.under ?? 0)
    }
}
