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
    @Entry var feedColumn: FeedColumn?
}

/// A row is as wide as its column says, and tells its stack one width for all. A lazy stack that hears of another width
/// guesses the heights of all its rows anew and puts them right a moment later.
struct OfColumn: ViewModifier {
    @Environment(\.feedColumn) private var column

    func body(content: Content) -> some View {
        content
            .frame(width: column?.wide, alignment: .leading)
            .frame(width: column == nil ? nil : FeedStand.widest, alignment: .leading)
    }
}

/// Words that fill a row, but for what is `beside` them in it. They keep their lines while the row goes along with an edge.
struct KeepsLines: ViewModifier {
    @Environment(\.feedColumn) private var column
    var beside: CGFloat = 0

    func body(content: Content) -> some View {
        content
            .frame(width: column.map { max(0, $0.lines - beside) }, alignment: .leading)
            .frame(minWidth: 0, maxWidth: .infinity, alignment: .leading)
    }
}
