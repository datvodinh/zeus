import AppRules
import SwiftUI

/// How wide a page of the desk is, or is about to be. What is in the page hears it before it is laid out, so that all of it
/// changes in one step. A page without one takes the width it is given, as on a phone.
struct PageRoom: Equatable {
    let wide: CGFloat
    /// How far what scrolls in it goes on under the sidebar and under the pane. It keeps its own width like that, whatever
    /// comes or goes beside the page.
    var ahead: CGFloat = 0
    var under: CGFloat = 0
    /// For how wide a page the words have their lines (`FeedLines`).
    let lines: CGFloat
}

extension EnvironmentValues {
    @Entry var pageRoom: PageRoom?
    /// Whether it has the little room of the pane, whatever the window is.
    @Entry var slim = false
}

extension View {
    /// Tells a page its room. However it gets there, the words in it have their new lines at once.
    func inRoom(_ room: PageRoom?) -> some View { environment(\.pageRoom, room).transaction(value: room?.lines) { $0.breaks = true } }
}

/// The lines of a page, which it keeps while an edge beside it is dragged. What comes or goes there gives it new ones at once.
@MainActor
final class PageLines {
    private let widest: CGFloat
    private var lines = FeedLines()
    private var stood = [Bool]()

    init(widest: CGFloat) { self.widest = widest }

    func room(_ wide: CGFloat, ahead: CGFloat = 0, under: CGFloat = 0) -> PageRoom {
        let (feed, stands) = (Double(min(wide, widest)), [ahead > 0, under > 0])
        if Edges.shared.moves, stands == stood { lines.follows(feed) } else { lines.rests(at: feed) }
        stood = stands
        return PageRoom(wide: wide, ahead: ahead, under: under, lines: CGFloat(lines.wide))
    }
}
