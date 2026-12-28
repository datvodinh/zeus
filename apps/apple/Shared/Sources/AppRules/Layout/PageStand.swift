/// How a page on a Mac stands in its room, which gets wider and narrower. The list and the pane lie over it, so what comes or
/// goes there changes nothing but what of the page shows.
public struct PageStand: Equatable, Sendable {
    /// Where it begins in its room.
    public private(set) var x = 0.0
    /// How wide it is, with what lies under the list and under the pane.
    public private(set) var all = 0.0
    /// How much of it lies under the list.
    public private(set) var ahead = 0.0
    /// How much of it shows.
    public private(set) var wide = 0.0
    public private(set) var lines = FeedLines()
    private let widest: Double

    public init(widest: Double) { self.widest = widest }

    public var under: Double { max(0, all - ahead - wide) }

    /// The window or an edge is on its way: this much shows now, and may go on.
    public mutating func steps(to room: Double, ahead: Double = 0, of all: Double) {
        if PageMoves.only(page: wide, room: room, widest: widest) {
            x = ahead + room / 2 - self.ahead - wide / 2
            return
        }
        lays(room, ahead, all)
        lines.follows(min(room, widest))
    }

    /// It takes this width in one step: the list or the pane comes or goes, or its room has the width it keeps.
    public mutating func stands(in room: Double, ahead: Double = 0, of all: Double) {
        lays(room, ahead, all)
        lines.rests(at: min(room, widest))
    }

    private mutating func lays(_ room: Double, _ ahead: Double, _ all: Double) {
        (x, wide, self.ahead, self.all) = (0, room, ahead, max(ahead + room, all))
    }
}
