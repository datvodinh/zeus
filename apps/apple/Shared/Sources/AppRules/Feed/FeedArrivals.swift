/// When the rows of a feed go. For what comes they wait, each where it stands, until it is laid out: a lazy stack makes
/// room for a row a few frames before it draws it. Then all of them go at once. What only grows or leaves they go for
/// right away. What is drawn while the others are on their way joins them where they are.
public struct FeedArrivals: Sendable {
    /// What a row does that has another place than it had.
    public enum Answer: Equatable, Sendable {
        case goes(FeedRide)
        /// It waits for the others. When all are there they go in the next turn, or else `patience` later at the latest.
        case waits(all: Bool)
    }

    /// What the rows are on their way for, and for how long.
    public struct Going: Equatable, Sendable {
        public let ride: FeedRide
        public let seconds: Double
    }

    private struct Row {
        let was: FeedRide.Place?
        let now: FeedRide.Place
    }

    private struct Began {
        var ride: FeedRide
        let at: Double
        /// The rows that went each for itself, none when they went together. The uppermost says what for.
        var rows: Set<String> = []
        var top = 0.0
    }

    /// How long the rows wait for one that is not laid out, in seconds.
    public static let patience = 0.12
    /// After this long the rows have arrived, whatever they went for.
    public static let arrives = 0.6
    private static let turn = 0.008

    private var seen: Set<String>?
    /// What came at the end and is not on the page yet, the last one first.
    private var awaited: [String] = []
    /// What the others went without.
    private var late: Set<String> = []
    private var held: [String: Row] = [:]
    private var going: [Began] = []
    private let gap: Double

    /// `gap` is what lies between two rows.
    public init(gap: Double) { self.gap = gap }

    /// The rows that are there as the feed opens. None of them comes in.
    public mutating func open(_ ids: [String]) { if seen == nil { seen = Set(ids) } }

    /// The feed leaves the screen. What comes before it opens again stands at its place then.
    public mutating func closes() { (seen, awaited, late, held, going) = (nil, [], [], [:], []) }

    public func isNew(_ id: String) -> Bool { seen.map { !$0.contains(id) } ?? false }

    /// The feed is about to draw these rows.
    public mutating func draws(_ ids: [String]) {
        awaited = ids.reversed().prefix { isNew($0) || held[$0] != nil && awaited.contains($0) }.filter { !late.contains($0) }
    }

    /// A row is gone, and new when it comes back.
    public mutating func leaves(_ id: String) { seen?.remove(id) }

    /// A row that came shows at its place, and nothing goes for it.
    public mutating func shows(_ id: String) {
        seen?.insert(id)
        awaited.removeAll { $0 == id }
    }

    public func joined(at time: Double) -> [Going] {
        going.filter { time - $0.at < Self.arrives }.map { Going(ride: $0.ride, seconds: time - $0.at) }
    }

    /// A row has another place than it had, or its first one as it comes.
    public mutating func moves(
        _ id: String, _ was: FeedRide.Place?, _ now: FeedRide.Place, page: Double, at time: Double
    ) -> Answer {
        if was == nil { seen?.insert(id) }
        if awaited.isEmpty, let was {
            let ride = FeedRide(stood: [(was: was, now: now)], gap: gap, page: page)
            goes(id, ride, top: now.below, at: time)
            return .goes(ride)
        }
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

    /// Those that waited go now, all the same way. Nil when the others went without them: they only join.
    public mutating func go(page: Double, at time: Double) -> FeedRide? {
        let rows = held.values
        let stood = rows.compactMap { row in row.was.map { (was: $0, now: row.now) } }
        let alone = awaited.isEmpty && stood.isEmpty
        late.formUnion(awaited.filter { held[$0] == nil })
        (held, awaited) = ([:], [])
        guard !alone || joined(at: time).isEmpty else { return nil }
        let ride = FeedRide(stood: stood, came: rows.filter { $0.was == nil }.map(\.now), gap: gap, page: page)
        begins(Began(ride: ride, at: time))
        return ride
    }

    private mutating func goes(_ id: String, _ ride: FeedRide, top: Double, at time: Double) {
        guard let last = going.last, !last.rows.isEmpty, !last.rows.contains(id), time - last.at <= Self.turn else {
            begins(Began(ride: ride, at: time, rows: [id], top: top))
            return
        }
        going[going.count - 1].rows.insert(id)
        if top > last.top { (going[going.count - 1].ride, going[going.count - 1].top) = (ride, top) }
    }

    private mutating func begins(_ one: Began) {
        going = one.ride.leaps ? [] : going.filter { one.at - $0.at < Self.arrives } + [one]
    }
}
