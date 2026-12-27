import AppRules
import Foundation
import Testing

/// In a long chat an answer opened a hole under your message for a moment: a lazy stack makes room for a row a few frames
/// before it draws it. And the mascot's line lit up at its place while an answer still stood there. Drawn frame by frame,
/// however late a row is and whatever the others are on their way for, no two of them ever part or lie over each other.
struct FeedArrivalsPropertyTests {
    private static let gap = 12.0
    private static let frame = 1.0 / 60
    private static let under = 65.0
    /// The mascot's line, always the last one.
    private static let line = "line"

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
        /// What came out from behind the line, which kept its place.
        var behind: Set<String> = []

        var places: [(String, FeedRide.Place)] {
            var low = FeedArrivalsPropertyTests.under
            return rows.reversed().map { row in
                defer { low += row.high + FeedArrivalsPropertyTests.gap }
                return (row.id, FeedRide.Place(below: low + row.high, high: row.high))
            }.reversed()
        }

        /// The rows that are drawn hear their places, in any order.
        mutating func lays(_ rng: inout SplitMix, at time: Double) {
            rule.draws(rows.map(\.id).filter { $0 != FeedArrivalsPropertyTests.line })
            if on[FeedArrivalsPropertyTests.line] != nil { behind.formUnion(rows.map(\.id).filter { on[$0] == nil }) }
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
                joins(id, at: time)
                return
            }
            if here, let was { on[id]?.waits += now.below - was.below }
            switch rule.moves(id, here ? was : nil, now, page: 800, at: time) {
            case .goes: stood(id, at: time)
            case .waits(let all): goesAt = all ? time : goesAt ?? time + FeedArrivals.patience
            }
        }

        private mutating func joins(_ id: String, at time: Double) {
            on[id]?.goes += rule.joined(at: time).map { ($0.ride.way, time - $0.seconds) }
        }

        private mutating func stood(_ id: String, at time: Double) {
            let way = on[id]?.waits ?? 0
            on[id]?.goes.append((way, time))
            on[id]?.waits = 0
        }

        /// The next turn, before or after a frame is drawn.
        mutating func turns(at time: Double) {
            guard let at = goesAt, at <= time else { return }
            goesAt = nil
            for (id, row) in on where !row.here { joins(id, at: time) }
            let ride = rule.go(page: 800, at: time)
            for (id, row) in on {
                if row.here, row.waits != 0 { stood(id, at: time) }
                if !row.here, let ride { on[id]?.goes.append((ride.way, time)) }
                on[id]?.here = true
            }
        }

        /// How far two rows that follow each other are from standing right, for all that are drawn.
        func parts(at time: Double) -> [Double] {
            let drawn = rows.map { row in
                row.id == FeedArrivalsPropertyTests.line && !behind.isEmpty ? nil : on[row.id]?.below(at: time).map { (top: $0, low: $0 - row.high) }
            }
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
        page.behind = []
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
                    if frame < late, page.goesAt != nil, page.rule.joined(at: time).isEmpty {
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

    /// Your message comes, the mascot's line a moment later, or a second message: whatever the others are on their way for
    /// by then, all of it goes as one page. The line is gone and there again between two of them.
    @Test func whatComesOnTheWayStaysInLineWithTheOthers() throws {
        for seed in 1...UInt64(500) {
            var rng = SplitMix(seed)
            var page = Self.page(&rng)
            var time = 1.0
            for one in 0..<12 {
                let lined = page.rows.last?.id == Self.line
                switch rng.next(lined ? 3 : 2) {
                case 0 where !lined:
                    page.rows.append((Self.line, 40, true))
                    page.behind = []
                case 2:
                    page.rows.removeLast()
                    page.on[Self.line] = nil
                    page.rule.leaves(Self.line)
                default:
                    page.rows.insert(("new \(one)", Double(30 + rng.next(200)), true), at: page.rows.count - (lined ? 1 : 0))
                }
                let frames = rng.next(3) == 0 ? 60 : 1 + rng.next(25)
                for frame in 0..<frames {
                    if frame == 0 { page.lays(&rng, at: time) }
                    page.turns(at: time)
                    let parts = page.parts(at: time)
                    try #require(parts.allSatisfy { abs($0) < 1 }, "seed \(seed), change \(one), frame \(frame): rows part by \(parts)")
                    try #require(page.on.values.allSatisfy { $0.here }, "seed \(seed), change \(one), frame \(frame): something waits for nothing")
                    time += rng.next(8) == 0 ? 0.004 : Self.frame
                }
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
            let shrunk = Set((0...rng.next(2)).map { _ in 4 + rng.next(page.rows.count - 4) })
            for at in shrunk { page.rows[at].high = 20 }
            let late = 1 + rng.next(3)
            for frame in 0..<40 {
                let time = 1 + Double(frame) * Self.frame
                if frame == late { for row in 0..<4 { page.rows[row].drawn = true } }
                if frame == 0 || frame == late { page.lays(&rng, at: time) }
                page.turns(at: time)
                let parts = page.parts(at: time)
                let first = frame < late ? 4 : 0
                let own = parts.enumerated().filter { !shrunk.contains($0.offset + first) && !shrunk.contains($0.offset + first + 1) }
                try #require(own.allSatisfy { abs($0.element) < 1 }, "seed \(seed), \(late) frames late, frame \(frame): rows part by \(parts)")
            }
        }
    }

    /// A chat you leave on a Mac stays as it was, and hears of what came meanwhile only as you come back to it.
    @Test func whatComesWhileTheFeedIsAwayStandsAtItsPlace() throws {
        let place = FeedRide.Place(below: Self.under, high: 40)
        for seed in 1...UInt64(200) {
            var rng = SplitMix(seed)
            var rule = FeedArrivals(gap: Self.gap)
            var rows = (0...rng.next(6)).map { "row \($0)" }
            rule.open(rows)
            for i in 0..<rng.next(3) {
                rows.append("before \(i)")
                rule.draws(rows)
                if rng.next(3) > 0 { _ = rule.moves("before \(i)", nil, place, page: 800, at: 1) }
            }
            if rng.next(2) == 0 { _ = rule.go(page: 800, at: 1) }
            rule.closes()
            for i in 0...rng.next(3) {
                rows.append("away \(i)")
                rule.draws(rows)
                try #require(!rows.contains(where: rule.isNew), "seed \(seed): nothing comes in while nobody sees it")
            }
            try #require(rule.joined(at: 1.05).isEmpty, "seed \(seed): no row is on its way any more")
            rule.open(rows)
            try #require(!rows.contains(where: rule.isNew), "seed \(seed): what came meanwhile is there as it opens")
            rows.append("after")
            rule.draws(rows)
            try #require(rule.isNew("after") && rule.moves("after", nil, place, page: 800, at: 2) == .waits(all: true), "seed \(seed)")
        }
    }
}
