/// Where the older rows of a long feed stand and which of them are drawn (docs/product/apps.md, A feed opens on its end).
/// A row's height is a guess until it was laid out once. The first row on screen is held at its place, so what the others
/// really take moves nothing you see. The rows begin at the top of their room again once the feed rests at its end.
public struct FeedShelf<ID: Hashable & Sendable>: Equatable, Sendable {
    /// What shows of these rows, in points above the end of the last one.
    public struct Sight: Equatable, Sendable {
        public let low: Double
        public let high: Double

        public init(low: Double, high: Double) {
            self.low = low
            self.high = max(low, high)
        }
    }

    private struct Held: Equatable, Sendable {
        let at: Int
        let top: Double
    }

    public let gap: Double
    public private(set) var ids: [ID] = []
    public private(set) var drawn = 0..<0
    public private(set) var wide = 0.0
    private var highs: [Double] = []
    private var sure: [Bool] = []
    private var ends = [0.0]
    private var held: Held?

    public init(gap: Double) { self.gap = gap }

    /// How high all rows are together, a row not laid out yet as it is guessed.
    public var whole: Double { ends[0] }

    /// The room they stand in. While a row is held it changes only for what is below that row.
    public var room: Double { held.map { $0.top + ends[$0.at] } ?? whole }

    /// How much room is left above the first row. Less than none: that much of the rows cannot be reached.
    public var slack: Double { room - whole }

    public func top(_ at: Int) -> Double { room - (ends.indices.contains(at) ? ends[at] : 0) }

    public func isSure(_ at: Int) -> Bool { sure.indices.contains(at) && sure[at] }

    /// The rows are these now. Those that were there before keep their heights, and the held one keeps its place.
    public mutating func takes(_ now: [ID], guess: (Int) -> Double) {
        guard now != ids else { return }
        let was = self
        let before = Dictionary(zip(was.ids, was.ids.indices)) { first, _ in first }
        let after = Dictionary(zip(now, now.indices)) { first, _ in first }
        ids = now
        highs = now.indices.map { at in before[now[at]].map { was.highs[$0] } ?? Self.even(guess(at)) }
        sure = now.map { id in before[id].map { was.sure[$0] } ?? false }
        measure()
        if let from = was.held?.at {
            let stays = (from..<was.ids.count).first { after[was.ids[$0]] != nil }
            held = stays.flatMap { at in after[was.ids[at]].map { Held(at: $0, top: was.top(at)) } } ?? Held(at: now.count, top: was.room)
        }
        let kept = was.drawn.compactMap { after[was.ids[$0]] }
        drawn = kept.min().flatMap { low in kept.max().map { low..<($0 + 1) } } ?? 0..<0
    }

    /// Another width makes every height a guess again: about as many words, in lines of another length.
    public mutating func widens(to now: Double) {
        guard now > 0, now != wide else { return }
        if wide > 0 {
            highs = highs.map { Self.even($0 * wide / now) }
            doubts()
            measure()
        }
        wide = now
    }

    /// Every height is a guess again.
    public mutating func doubts() { sure = sure.map { _ in false } }

    /// These rows were laid out and are this high.
    public mutating func learns(_ found: [(at: Int, high: Double)]) {
        for row in found where highs.indices.contains(row.at) {
            highs[row.at] = Self.even(row.high)
            sure[row.at] = true
        }
        measure()
    }

    /// Holds the first row that shows. That moves nothing.
    public mutating func holds(_ sight: Sight) {
        let at = rows(in: sight).lowerBound
        held = Held(at: at, top: top(at))
    }

    /// Lets the rows begin at the top of their room again.
    public mutating func settles() { held = nil }

    /// Takes over what a layout found out.
    public mutating func takes(over laid: Self) {
        guard laid.ids == ids else { return }
        let drawn = drawn
        self = laid
        self.drawn = drawn
    }

    /// Draws what shows, and one more row at each end until `ahead` points beyond it are drawn too, so that no frame has
    /// to build many. Rows go again once they are twice as far away. Says whether anything changed.
    @discardableResult public mutating func draws(_ sight: Sight, ahead: Double) -> Bool {
        let shows = rows(in: sight)
        let wants = rows(in: Sight(low: sight.low - ahead, high: sight.high + ahead))
        let stays = drawn.clamped(to: rows(in: Sight(low: sight.low - 2 * ahead, high: sight.high + 2 * ahead)))
        let joins = !stays.isEmpty && stays.lowerBound <= shows.upperBound && shows.lowerBound <= stays.upperBound
        var low = joins ? min(stays.lowerBound, shows.lowerBound) : shows.lowerBound
        var high = joins ? max(stays.upperBound, shows.upperBound) : shows.upperBound
        if wants.lowerBound < low { low -= 1 }
        if wants.upperBound > high { high += 1 }
        defer { drawn = low..<high }
        return drawn != low..<high
    }

    /// The closest row whose height is still a guess, at most `most` rows above what is drawn, then below it.
    public func unsure(within most: Int) -> Int? {
        sure[..<drawn.lowerBound].suffix(most).lastIndex(of: false) ?? sure[drawn.upperBound...].firstIndex(of: false)
    }

    private func rows(in sight: Sight) -> Range<Int> {
        let low = first { ends[$0] - highs[$0] < sight.high }
        return low..<max(low, first { ends[$0] <= sight.low })
    }

    /// The first row for which `holds` is true. It is true for every row after one.
    private func first(_ holds: (Int) -> Bool) -> Int {
        var low = 0
        var high = ids.count
        while low < high {
            let at = (low + high) / 2
            if holds(at) { high = at } else { low = at + 1 }
        }
        return low
    }

    private mutating func measure() {
        ends = Array(repeating: 0, count: ids.count + 1)
        for at in ids.indices.reversed() { ends[at] = highs[at] + (at + 1 < ids.count ? gap + ends[at + 1] : 0) }
    }

    /// Eighths of a point add up without a remainder, however often a row's place is worked out anew.
    private static func even(_ high: Double) -> Double { (max(0, high) * 8).rounded(.up) / 8 }
}
