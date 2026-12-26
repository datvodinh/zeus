/// When the rows of a feed go. For what comes they wait, each where it stands, until it is laid out: a lazy stack makes
/// room for a row a few frames before it draws it. Then all of them go at once. What only grows or leaves they go for
/// right away, and a row the stack draws a moment later joins them where they are on their way.
public struct FeedArrivals: Sendable {
    /// What a row does that has another place than it had.
    public enum Answer: Equatable, Sendable {
        /// It goes, as if it had been on its way for so long.
        case goes(FeedRide, seconds: Double)
        /// It waits for the others. When all are there they go in the next turn, or else `patience` later at the latest.
        case waits(all: Bool)
    }

    private struct Row {
        let was: FeedRide.Place?
        let now: FeedRide.Place
    }

    private struct Going {
        let ride: FeedRide
        let began: Double
        let top: Double
    }

    /// How long the rows wait for one that is not laid out, in seconds.
    public static let patience = 0.12
    /// How long after the others a row may still join them. A lazy stack takes a few frames.
    private static let joins = 0.25
    private static let turn = 0.008

    private var seen: Set<String>?
    /// What came at the end and is not on the page yet, the last one first.
    private var awaited: [String] = []
    /// What the others went without.
    private var late: Set<String> = []
    private var held: [String: Row] = [:]
    private var going: Going?
    private let gap: Double

    /// `gap` is what lies between two rows.
    public init(gap: Double) { self.gap = gap }

    /// The rows that are there as the feed opens. None of them comes in.
    public mutating func open(_ ids: [String]) { if seen == nil { seen = Set(ids) } }

    public func isNew(_ id: String) -> Bool { seen.map { !$0.contains(id) } ?? false }

    /// The feed is about to draw these rows.
    public mutating func draws(_ ids: [String]) {
        awaited = ids.reversed().prefix { isNew($0) || held[$0] != nil && awaited.contains($0) }.filter { !late.contains($0) }
    }

    /// A row that came shows at its place, and nothing goes for it.
    public mutating func shows(_ id: String) {
        seen?.insert(id)
        awaited.removeAll { $0 == id }
    }

    /// What the rows are on their way for, and since when.
    public func joined(at time: Double) -> (ride: FeedRide, seconds: Double)? {
        going.flatMap { time - $0.began < Self.joins ? ($0.ride, time - $0.began) : nil }
    }

    /// A row has another place than it had, or its first one as it comes.
    public mutating func moves(
        _ id: String, _ was: FeedRide.Place?, _ now: FeedRide.Place, page: Double, at time: Double
    ) -> Answer {
        if was == nil { seen?.insert(id) }
        if awaited.isEmpty, let was {
            let ride = FeedRide(stood: [(was: was, now: now)], gap: gap, page: page)
            if going.map({ now.below >= $0.top || time - $0.began > Self.turn }) ?? true { going = Going(ride: ride, began: time, top: now.below) }
            return .goes(ride, seconds: 0)
        }
        if awaited.isEmpty, let (ride, seconds) = joined(at: time) { return .goes(ride, seconds: seconds) }
        held[id] = Row(was: held[id]?.was ?? was, now: now)
        return .waits(all: was == nil && isWhole(page))
    }

    /// Whether all that came is laid out, or so much of it that no row goes any way.
    private func isWhole(_ page: Double) -> Bool {
        for id in awaited {
            guard let row = held[id] else { return false }
            if FeedRide.leaps(row.now.below, page: page) { return true }
        }
        return true
    }

    /// Those that waited go now, all the same way.
    public mutating func go(page: Double, at time: Double) -> FeedRide? {
        guard !held.isEmpty else { return nil }
        let rows = held.values
        late.formUnion(awaited.filter { held[$0] == nil })
        (held, awaited) = ([:], [])
        let stood = rows.compactMap { row in row.was.map { (was: $0, now: row.now) } }
        let ride = FeedRide(stood: stood, came: rows.filter { $0.was == nil }.map(\.now), gap: gap, page: page)
        going = Going(ride: ride, began: time, top: rows.map(\.now.below).max() ?? 0)
        return ride
    }
}
