import AppRules
import Testing

/// An answer of more than seven lines moved everything above it a part of the way at once (1.30.0), and in a long chat it
/// opened a hole under your message for a moment. A line you pressed and a message you deleted started from a wrong place.
struct FeedRidePropertyTests {
    private static let runs = 1_000
    private static let gap = 12.0

    /// Rows with the gap between them, and what stands under the last one.
    private struct Column {
        var rows: [Double]
        var under: Double

        var places: [FeedRide.Place] {
            var low = under
            return rows.reversed().map { high in
                defer { low += high + FeedRidePropertyTests.gap }
                return FeedRide.Place(below: low + high, high: high)
            }.reversed()
        }
    }

    private static func column(_ rng: inout SplitMix) -> Column {
        let lined = rng.next(3) > 0
        return Column(rows: (0..<(1 + rng.next(9))).map { _ in Double(20 + rng.next(400)) }, under: Double(lined ? 60 + rng.next(80) : 5 + rng.next(18)))
    }

    /// Whatever comes at the end, and whatever happens to the line under it in the same moment: what stood there starts
    /// where it stood, what came starts one gap under it, and all of it goes the same way. So no hole opens between two
    /// rows and none lies over another, however far they are on their way. What came shows only above the line.
    @Test func whatComesGoesAsOnePageWithWhatStoodThere() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let page = Double(500 + rng.next(700))
            var column = Self.column(&rng)
            for step in 0..<20 {
                let was = column.places
                column.rows += (0..<(1 + rng.next(3))).map { _ in Double(20 + rng.next(600)) }
                if rng.next(4) == 0 { column.under = max(0, column.under + Double(rng.next(80)) - 40) }
                let now = column.places
                let came = Array(now[was.count...])
                let ride = FeedRide(stood: Array(zip(was, now)), came: came, gap: Self.gap, page: page)
                for (row, old) in was.enumerated() {
                    try #require(now[row].below - ride.way == old.below, "seed \(seed), step \(step): row \(row) jumped before it went")
                }
                let end = was.last.map { $0.under - Self.gap } ?? 0
                try #require(came[0].below - ride.way == end, "seed \(seed), step \(step): what came starts \(came[0].below - ride.way - end) off")
                let shows = came.map { $0.under - ride.shows($0, gap: Self.gap) }
                if (was.last?.under ?? 0) > 24 {
                    let top = came[came.count - 1].under - Self.gap
                    try #require(shows.allSatisfy { $0 == top }, "seed \(seed), step \(step): it shows down to \(shows), the line stands at \(top)")
                } else {
                    try #require(shows.allSatisfy { $0 == -.infinity }, "seed \(seed), step \(step): nothing stands there, and it is cut at \(shows)")
                }
            }
        }
    }

    /// Whatever row grows, shrinks or leaves, those above it start where they stood and those under it do not move. What
    /// is new of a row that grew never shows over what stands under it.
    @Test func aRowThatChangesMovesOnlyWhatIsAboveIt() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var column = Self.column(&rng)
            for step in 0..<20 {
                let was = column.places
                let at = rng.next(was.count)
                let by = Double(rng.next(900)) - 450
                column.rows[at] = max(20, column.rows[at] + by)
                let now = column.places
                for (row, old) in was.enumerated() {
                    let ride = FeedRide(stood: [(old, now[row])], gap: Self.gap, page: 5_000)
                    try #require(now[row].below - ride.way == old.below, "seed \(seed), step \(step): row \(row) jumped before it went")
                    if row > at { try #require(ride.way == 0, "seed \(seed), step \(step): row \(row) under it moved \(ride.way)") }
                }
                let shows = FeedRide.shows(was[at], now[at], gap: Self.gap)
                if now[at].high > was[at].high, was[at].under > 24 {
                    let under = at + 1 < now.count ? now[at + 1].below : now[at].under - Self.gap
                    try #require(now[at].under - shows == under, "seed \(seed), step \(step): row \(at) shows over what stands under it")
                } else {
                    try #require(shows == .infinity, "seed \(seed), step \(step): row \(at) is cut though nothing of it is new")
                }
            }
        }
    }

    /// The words about a thread come over its line. The rows above go for them on their own, and the words join: they
    /// start behind what stands under them, and show nothing of themselves over it.
    @Test func whatComesInTheMiddleComesOutFromBehindWhatStandsUnderIt() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var column = Self.column(&rng)
            let at = rng.next(column.rows.count)
            let was = column.places
            column.rows.insert(Double(20 + rng.next(600)), at: at)
            let now = column.places
            let alone = FeedRide(stood: [], came: [now[at]], gap: Self.gap, page: 5_000)
            let rides = at > 0 ? [FeedRide(stood: [(was[at - 1], now[at - 1])], gap: Self.gap, page: 5_000), alone] : [alone]
            for ride in rides {
                try #require(ride.way == now[at].high + Self.gap, "seed \(seed): the words go \(ride.way) for a height of \(now[at].high)")
                let under = at + 1 < now.count ? now[at + 1].below : now[at].under - Self.gap
                try #require(now[at].under - ride.shows(now[at], gap: Self.gap) == under, "seed \(seed): row \(at) shows over what stands under it")
            }
        }
    }

    /// One thing that comes, however long, moves what stood there by one page at most: a lazy stack lets go of rows that
    /// are further away, and the page was black until the answer was drawn. No row ever goes further than a page and a
    /// half, and only what is gone from the page leaps.
    @Test func nothingLeapsThatThePageStillShows() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let page = Double(400 + rng.next(900))
            var column = Self.column(&rng)
            for step in 0..<20 {
                let was = column.places
                let high = Double(20 + rng.next(9_000))
                column.rows.append(min(high, page))
                let one = FeedRide(stood: Array(zip(was, column.places)), came: [column.places[was.count]], gap: Self.gap, page: page)
                try #require(!one.leaps && one.way <= page + Self.gap, "seed \(seed), step \(step): \(high) moved the page by \(one.way)")
                column.rows += (0..<rng.next(6)).map { _ in Double(20 + rng.next(900)) }
                let now = column.places
                let ride = FeedRide(stood: Array(zip(was, now)), came: Array(now[was.count...]), gap: Self.gap, page: page)
                let gone = now[..<was.count].allSatisfy { $0.under > page }
                try #require(gone || !ride.leaps, "seed \(seed), step \(step): it leaps \(ride.way) on a page of \(page) that still shows a row")
                try #require(ride.leaps || ride.way <= page * 1.5, "seed \(seed), step \(step): it goes \(ride.way) on a page of \(page)")
            }
        }
    }
}
