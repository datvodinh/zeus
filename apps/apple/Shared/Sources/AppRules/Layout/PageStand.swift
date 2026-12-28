/// How a page on a Mac stands in its room, which gets wider and narrower. It goes on under the pane, as far as the window,
/// so a pane that comes or goes changes nothing but what of the page shows.
public struct PageStand: Equatable, Sendable {
    /// Where it begins in its room.
    public private(set) var x = 0.0
    /// How wide it is, with what lies under the pane.
    public private(set) var all = 0.0
    /// How much of that shows.
    public private(set) var wide = 0.0
    public private(set) var lines = FeedLines()
    /// Its lines have the width it is on its way to.
    public private(set) var knows = false
    private let widest: Double

    public init(widest: Double) { self.widest = widest }

    public var under: Double { max(0, all - wide) }

    /// Its room is as wide as this now and may go on.
    public mutating func steps(to room: Double, of all: Double) {
        if PageMoves.only(page: wide, room: room, widest: widest) {
            x = (room - wide) / 2
            return
        }
        (x, wide, self.all) = (0, room, max(room, all))
        if !knows { lines.follows(min(room, widest)) }
    }

    /// The sidebar comes or goes, and at the end the page is as wide as this.
    public mutating func knows(_ room: Double) {
        lines.rests(at: min(room, widest))
        knows = true
    }

    /// It takes this width in one step: the pane comes or goes, or its room has the width it keeps.
    public mutating func stands(in room: Double, of all: Double) {
        (x, wide, self.all, knows) = (0, room, max(room, all), false)
        lines.rests(at: min(room, widest))
    }
}
