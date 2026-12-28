import DesignSystem
import SwiftUI

/// How wide the rows of a feed are on a page of the desk, and the lines of what is said in them.
struct FeedColumn: Equatable {
    let wide: CGFloat
    let lines: CGFloat

    @MainActor
    init(_ page: PageRoom, slim: Bool) {
        let (most, sides) = (slim ? .infinity : FeedStand.widest, 2 * FeedStand.side(slim: slim))
        wide = max(0, min(most, page.wide) - sides)
        lines = max(0, min(most, page.lines) - sides)
    }
}

extension EnvironmentValues {
    @Entry var feedColumn: CGFloat?
    /// On its own, so an edge that is dragged says nothing to the words until they get other lines.
    @Entry var feedLines: CGFloat?
    @Entry var feedRow: String?
}

/// A row is as wide as its column says, and tells its stack one width for all. A lazy stack that hears of another width
/// guesses the heights of all its rows anew and puts them right a moment later.
struct OfColumn: ViewModifier {
    @Environment(\.feedColumn) private var column

    func body(content: Content) -> some View {
        content
            .frame(width: column, alignment: .leading)
            .frame(width: column == nil ? nil : FeedStand.widest, alignment: .leading)
    }
}

/// What holds the rows is as wide as their column again. Else the page around it would get the one width of all columns,
/// and a chat or a thread narrower than that would stand too far to the left.
struct HoldsColumn: ViewModifier {
    @Environment(\.feedColumn) private var column

    func body(content: Content) -> some View { content.frame(width: column, alignment: .leading) }
}

/// Words that fill a row, but for what is `beside` them in it. They keep their lines while the row goes along with an edge.
struct KeepsLines: ViewModifier {
    @Environment(\.feedLines) private var lines
    var beside: CGFloat = 0
    var cuts = false

    func body(content: Content) -> some View {
        if Kit.wide {
            content
                .modifier(StandsStill(wide: lines.map { max(0, $0 - beside) }, cuts: cuts))
                .frame(minWidth: 0, maxWidth: .infinity, alignment: .leading)
        } else {
            content.frame(maxWidth: .infinity, alignment: .leading)
        }
    }
}

/// Words that get their new lines all at once. SwiftUI would send each piece of a line on its own way to its new place,
/// across the others. They keep to one part of their row while it grows or shrinks around them (`FeedRead`), and what
/// has no room in it yet is cut, here or by the card they stand on.
struct StandsStill: ViewModifier {
    @Environment(\.feedStand) private var stand
    @Environment(\.feedRow) private var row
    @Environment(\.feedLines) private var lines
    var wide: CGFloat?
    var cuts = false
    /// A bubble is as wide as its words. It has its new size at once too, at your side of the feed, and nothing is cut. It
    /// stays in the middle of its row, so one more line lies in the room between two rows and not over one of them.
    var bubble = false

    func body(content: Content) -> some View {
        if Kit.wide {
            let side: CGFloat = bubble ? 1 : 0
            let read = stand.flatMap { stand in lines.map { stand.breaks.part(of: row, lines: $0, in: stand) } } ?? 0
            let part = bubble ? 0.5 : read
            let still =
                content
                .modifier(Shifts(side: -side, part: -part))
                .frame(width: wide, alignment: .leading)
                .transaction { if $0.breaks { $0.animation = nil } }
                .modifier(Shifts(side: side, part: part))
            if cuts { still.clippedHigh() } else { still }
        } else {
            content
        }
    }
}

/// Along by a part of how wide and how high the content is. With an animation this hears its size in each picture, and
/// without one the size it will have: one around the other they move it by what is still missing, and at rest by nothing.
private struct Shifts: GeometryEffect {
    let side: CGFloat
    let part: CGFloat

    nonisolated func effectValue(size: CGSize) -> ProjectionTransform {
        ProjectionTransform(CGAffineTransform(translationX: side * size.width, y: part * size.height))
    }
}
