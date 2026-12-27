/// How a page follows its room while that gets wider or narrower, many times a second. One with nothing beside its middle
/// only moves. Any other is laid out, and when the steps come faster than two pages can be, those side by side take turns.
/// When the last step is over, each page has to be laid out once more.
public struct PageTurns: Equatable, Sendable {
    public enum Stand: Equatable, Sendable {
        case laidOut
        /// It keeps its width, in the middle of the room.
        case moves
        /// It keeps its width for this step, at the side of the room that stays where it is.
        case waits
    }

    /// A step that comes later than this, in seconds, is the first of another movement.
    public static let apart = 0.05

    /// No more of a page's width than this has anything on it.
    public let widest: Double
    /// The second of two pages side by side. It is laid out when the first one waits.
    public let second: Bool
    private var last = -Double.infinity
    private var steps = 0

    public init(widest: Double = .infinity, second: Bool = false) {
        self.widest = widest
        self.second = second
    }

    /// The room has another width. `fast` is a display that shows a step sooner than both pages can be laid out.
    public mutating func steps(now: Double, fast: Bool) {
        steps = fast && now - last < Self.apart ? steps + 1 : 0
        last = now
    }

    public func stand(page: Double, room: Double) -> Stand {
        guard page > 0, page != room else { return .laidOut }
        if min(page, room) >= widest { return .moves }
        return max(page, room) < widest && steps > 0 && steps.isMultiple(of: 2) == second ? .waits : .laidOut
    }
}
