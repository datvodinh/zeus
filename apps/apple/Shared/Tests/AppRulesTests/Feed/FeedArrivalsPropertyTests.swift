import AppRules
import Foundation
import Testing

/// In a long chat an answer opened a hole under your message for a moment: a lazy stack makes room for a row a few frames
/// before it draws it, and what stood there was on its way already. Drawn frame by frame, whatever order the rows report
/// their places in and however late one is, no two of them ever part or lie over each other.
struct FeedArrivalsPropertyTests {
    private static let gap = 12.0
    private static let frame = 1.0 / 60
    private static let under = 65.0

    /// A row as the app draws it: at its place, less the way it still has to go.
    private struct Drawn {
        var place: FeedRide.Place?
        var here = true
        var waits = 0.0
        var goes: [(way: Double, since: Double)] = []

        func below(at time: Double) -> Double? {
            guard here, let place else { return nil }
            return place.below - waits - goes.reduce(0) { $0 + $1.way * Self.left(time - $1.since) }
        }

        /// How much of a spring's way is left after some time.
        private static func left(_ seconds: Double) -> Double {
            let w = 2 * Double.pi / 0.36
            return (1 + w * seconds) * exp(-w * seconds)
        }
    }

    private struct Page {
        var rows: [(id: String, high: Double, drawn: Bool)]
        var on: [String: Drawn] = [:]
        var rule = FeedArrivals(gap: FeedArrivalsPropertyTests.gap)
        var goesAt: Double?

        var places: [(String, FeedRide.Place)] {
            var low = FeedArrivalsPropertyTests.under
            return rows.reversed().map { row in
                defer { low += row.high + FeedArrivalsPropertyTests.gap }
                return (row.id, FeedRide.Place(below: low + row.high, high: row.high))
            }.reversed()
        }

        /// The rows that are drawn hear their places, in any order.
        mutating func lays(_ rng: inout SplitMix, at time: Double) {
            rule.draws(rows.map(\.id))
            let shown = Set(rows.filter(\.drawn).map(\.id))
            var places = places.filter { shown.contains($0.0) }
            while !places.isEmpty {
                let (id, now) = places.remove(at: rng.next(places.count))
                let was = on[id]?.place
                if was?.below == now.below { continue }
                on[id, default: Drawn(here: !rule.isNew(id))].place = now
                moved(id, was, now, at: time)
            }
        }

        private mutating func moved(_ id: String, _ was: FeedRide.Place?, _ now: FeedRide.Place, at time: Double) {
            let here = on[id]?.here == true
            if was == nil, here {
                if let (ride, seconds) = rule.joined(at: time) { on[id]?.goes.append((ride.way, time - seconds)) }
                return
            }
            if here, let was { on[id]?.waits += now.below - was.below }
            switch rule.moves(id, here ? was : nil, now, page: 800, at: time) {
            case .goes(let ride, let seconds): starts(id, ride, time - seconds)
            case .waits(let all): goesAt = all ? time : goesAt ?? time + FeedArrivals.patience
            }
        }

        private mutating func starts(_ id: String, _ ride: FeedRide, _ since: Double) {
            let way = on[id]?.here == true ? on[id]?.waits ?? 0 : ride.way
            on[id]?.waits = 0
            on[id]?.here = true
            on[id]?.goes.append((way, since))
        }

        /// The next turn, before or after a frame is drawn.
        mutating func turns(at time: Double) {
            guard let at = goesAt, at <= time else { return }
            goesAt = nil
            let all = on.filter { $0.value.waits != 0 || !$0.value.here }.map(\.key)
            guard let ride = rule.go(page: 800, at: time) else { return }
            for id in all { starts(id, ride, time) }
        }

        /// How far two rows that follow each other are from standing right, for all that are drawn.
        func parts(at time: Double) -> [Double] {
            let drawn = rows.map { row in on[row.id]?.below(at: time).map { (top: $0, low: $0 - row.high) } }
            return zip(drawn, drawn.dropFirst()).compactMap { above, under in
                guard let above, let under else { return nil }
                return above.low - under.top - FeedArrivalsPropertyTests.gap
            }
        }
    }

    private static func page(_ rng: inout SplitMix) -> Page {
        var page = Page(rows: (0..<(3 + rng.next(5))).map { ("old \($0)", Double(40 + rng.next(160)), true) })
        page.rule.open(page.rows.map(\.id))
        page.lays(&rng, at: 0)
        return page
    }

    @Test func whatALazyStackDrawsLateComesWithoutAHole() throws {
        for seed in 1...UInt64(500) {
            var rng = SplitMix(seed)
            var page = Self.page(&rng)
            for one in 0..<4 {
                let began = 1 + Double(one)
                let stood = page.rows.compactMap { page.on[$0.id]?.below(at: began) }
                let first = page.rows.count
                let came = (0..<(1 + rng.next(3))).map { i in
                    let late = rng.next(12) == 0 ? 8 + rng.next(4) : rng.next(4)
                    let high = Double(40 + rng.next(300))
                    return (id: "new \(one) \(i)", high: high, guess: late < 7 ? Double(40 + rng.next(200)) : high, late: late)
                }
                page.rows += came.map { ($0.id, $0.guess, false) }
                let late = came.map(\.late).max() ?? 0
                for frame in 0..<40 {
                    let time = began + Double(frame) * Self.frame
                    for (i, row) in came.enumerated() where row.late == frame { page.rows[first + i] = (row.id, row.high, true) }
                    if frame <= late { page.lays(&rng, at: time) }
                    if rng.next(2) == 0 { page.turns(at: time) }
                    let parts = page.parts(at: time)
                    try #require(parts.allSatisfy { abs($0) < 1 }, "seed \(seed), \(late) frames late, frame \(frame): rows part by \(parts)")
                    if frame < late, page.goesAt != nil {
                        let now = page.rows.compactMap { page.on[$0.id]?.below(at: time) }
                        let still = zip(now, stood).allSatisfy { abs($0 - $1) < 1 }
                        try #require(still, "seed \(seed), frame \(frame): the page goes before what comes is laid out")
                    }
                    page.turns(at: time)
                }
                try #require(page.on.values.allSatisfy { $0.here }, "seed \(seed): a row that came never showed")
            }
        }
    }

    /// An answer can come above a message that is still on its way out. What is above the answer goes at once.
    @Test func whatComesBetweenRowsJoinsThoseAboveIt() throws {
        for seed in 1...UInt64(500) {
            var rng = SplitMix(seed)
            var page = Self.page(&rng)
            let at = 1 + rng.next(page.rows.count - 1)
            page.rows.insert(("new", Double(40 + rng.next(160)), false), at: at)
            let late = rng.next(4)
            for frame in 0..<40 {
                let time = 1 + Double(frame) * Self.frame
                if frame == late { page.rows[at].drawn = true }
                if frame <= late { page.lays(&rng, at: time) }
                page.turns(at: time)
                guard frame >= late else { continue }
                let parts = page.parts(at: time).prefix(at)
                try #require(parts.allSatisfy { abs($0) < 1 }, "seed \(seed), \(late) frames late, frame \(frame): rows part by \(parts)")
            }
        }
    }

    /// A message you delete brings rows down that were above the page: the stack draws them a few frames later.
    @Test func whatComesDownIntoThePageJoinsTheOthersOnTheirWay() throws {
        for seed in 1...UInt64(500) {
            var rng = SplitMix(seed)
            var page = Self.page(&rng)
            page.rows.insert(contentsOf: (0..<4).map { ("above \($0)", Double(40 + rng.next(160)), false) }, at: 0)
            page.rule.open(page.rows.map(\.id))
            for id in 0..<4 { page.rule.shows("above \(id)") }
            let at = 4 + rng.next(page.rows.count - 4)
            page.rows[at].high = 20
            let late = 1 + rng.next(3)
            for frame in 0..<40 {
                let time = 1 + Double(frame) * Self.frame
                if frame == late { for row in 0..<4 { page.rows[row].drawn = true } }
                if frame == 0 || frame == late { page.lays(&rng, at: time) }
                page.turns(at: time)
                let parts = page.parts(at: time)
                let own = parts.enumerated().filter { $0.offset != at - (frame < late ? 4 : 0) && $0.offset != at - 1 - (frame < late ? 4 : 0) }
                try #require(own.allSatisfy { abs($0.element) < 1 }, "seed \(seed), \(late) frames late, frame \(frame): rows part by \(parts)")
            }
        }
    }
}
