import AppRules
import DesignSystem
import SwiftUI

/// A feed whose page gets wider or narrower. Its scroll view goes on under what stands beside the page and keeps its width
/// that way: SwiftUI puts the rows of one that changes its width at a wrong place for a picture. All else changes in one
/// step and moves as one: the words have their new lines at once, and rows, bubbles and box go to their places together.
struct Widens: ViewModifier {
    @Environment(\.pageRoom) private var room
    @Environment(\.slim) private var slim
    let stand: FeedStand

    func body(content: Content) -> some View {
        if Kit.wide {
            content
                .contentMargins(.trailing, room?.under ?? 0, for: .scrollIndicators)
                .padding(.leading, -(room?.ahead ?? 0))
                .padding(.trailing, -(room?.under ?? 0))
                .background { if let room { Paces(stand: stand, lines: FeedColumn(room, slim: slim).lines) } }
                .transaction(value: room) { if $0.animation != nil { $0.unfolds = true } }
                .transaction(value: room?.lines) {
                    if $0.animation == nil, !$0.disablesAnimations { $0.animation = .settle.inStep }
                    ($0.unfolds, $0.breaks) = (true, true)
                }
        } else {
            content
        }
    }
}

/// Hears in each picture how far the feed is on its way to its new lines, in the same step as all that moves in it.
private struct Paces: View, Animatable {
    let stand: FeedStand
    var lines: CGFloat

    nonisolated var animatableData: CGFloat {
        get { lines }
        set { lines = newValue }
    }

    var body: some View {
        Color.clear.frame(width: 0, height: 0).accessibilityHidden(true).onChange(of: lines) { _, now in stand.breaks.goes(at: now, in: stand) }
    }
}

/// The column of a feed, in the middle of what of its page shows.
struct InPage: ViewModifier {
    @Environment(\.pageRoom) private var room
    @Environment(\.slim) private var slim

    func body(content: Content) -> some View {
        let column = room.map { FeedColumn($0, slim: slim) }
        content
            .environment(\.feedColumn, column?.wide)
            .environment(\.feedLines, column?.lines)
            .frame(maxWidth: .infinity)
            .padding(.leading, room?.ahead ?? 0)
            .padding(.trailing, room?.under ?? 0)
    }
}
