import AppRules
import Testing

struct FeedReadTests {
    private static let page = 800.0

    private func rows(_ rows: [String: (above: Double, high: Double)]) -> [String: FeedRead.Place] {
        rows.mapValues { FeedRead.Place(above: $0.above, high: $0.high) }
    }

    private func reads(_ all: [String: (above: Double, high: Double)], gone: Double, most: Double = 10_000) -> FeedRead? {
        FeedRead(rows(all), on: FeedRead.Page(gone: gone, reach: 0...most, high: Self.page))
    }

    @Test func youReadTheRowThatCoversTheMiddle() {
        let rows = ["over": (above: 0.0, high: 300.0), "read": (above: 312, high: 400), "under": (above: 724, high: 276)]
        #expect(reads(rows, gone: 0)?.row == "read")
        #expect(reads(rows, gone: 200)?.row == "read")
        #expect(reads(rows, gone: 330)?.row == "under")
        #expect(reads(["low": (above: 500, high: 300)], gone: 0) == nil)
        #expect(reads(rows, gone: 0, most: 0) == nil)
    }

    @Test func aRowThatBeginsOnThePageKeepsItsFirstLine() throws {
        let read = try #require(reads(["read": (above: 1_300, high: 200)], gone: 1_000))
        #expect(read.part(of: "read") == 0)
        #expect(read.gone(rows(["read": (above: 1_300, high: 260)])) == 1_000)
        #expect(read.gone(rows(["read": (above: 1_384, high: 260)])) == 1_084)
    }

    @Test func oneThatBeganAboveThePageKeepsTheLineInTheMiddle() throws {
        let read = try #require(reads(["read": (above: 1_000, high: 2_000)], gone: 1_600))
        #expect(read.part(of: "read") == 0.5)
        #expect(read.gone(rows(["read": (above: 1_000, high: 2_200)])) == 1_700)
    }

    @Test func atTheEndEveryRowKeepsItsLastLine() {
        #expect(FeedRead.end.row == nil)
        #expect(FeedRead.end.part(of: "any") == 1)
        #expect(FeedRead.end.part(of: nil) == 1)
        #expect(FeedRead.end.gone([:]) == nil)
    }

    @Test func rowsAboveKeepTheirLastLineAndThoseUnderItTheirFirst() throws {
        let all = ["over": (above: 1_000.0, high: 286.0), "read": (above: 1_300, high: 200), "under": (above: 1_514, high: 90)]
        let read = try #require(reads(all, gone: 1_000))
        #expect(["over", "read", "under", "new", nil].map { read.part(of: $0) } == [1, 0, 0, 0, 0])
    }

    @Test func noPageGoesPastTheStartOrTheEndOfItsFeed() throws {
        let long = ["read": (above: 1_300.0, high: 400.0), "under": (above: 1_714, high: 300)]
        let nearItsEnd = try #require(reads(long, gone: 1_200, most: 1_230))
        #expect(nearItsEnd.gone(rows(["read": (above: 1_300, high: 380), "under": (above: 1_694, high: 280)])) == 1_190)
        let atItsStart = try #require(reads(["over": (above: 16, high: 200), "read": (above: 230, high: 600)], gone: 20))
        #expect(atItsStart.gone(rows(["over": (above: 16, high: 120), "read": (above: 150, high: 600)])) == 0)
    }
}

/// With the panel open, what you had been reading stood 47 points lower (1.33.1), and on the way there it went up and down.
/// Rows and page go from old to new in the same step, and whatever lines come and go, the words you read do not move.
struct FeedReadPropertyTests {
    private static let gap = 14.0

    private static func places(_ rows: [Double]) -> [String: FeedRead.Place] {
        var above = 16.0
        var all: [String: FeedRead.Place] = [:]
        for (row, high) in rows.enumerated() {
            all["\(row)"] = FeedRead.Place(above: above, high: high)
            above += high + gap
        }
        return all
    }

    private static func page(_ rows: [String: FeedRead.Place], _ gone: Double, _ high: Double) -> FeedRead.Page {
        FeedRead.Page(gone: gone, reach: 0...max(0, (rows.values.map { $0.above + $0.high }.max() ?? 0) - high), high: high)
    }

    private static func between(_ was: Double, _ now: Double, _ way: Double) -> Double { was + (now - was) * way }

    @Test func theWordsYouReadStandStillAtEveryMoment() throws {
        var ended = 0
        for seed in 1...UInt64(400) {
            var rng = SplitMix(seed)
            let high = Double(400 + rng.next(900))
            var rows = (0..<(3 + rng.next(30))).map { _ in Double(20 + rng.next(rng.pick([60, 400, 2_000]))) }
            var gone = 0.0
            for step in 0..<12 {
                let was = Self.places(rows)
                let reach = Self.page(was, 0, high).reach
                if step.isMultiple(of: 3) { gone = Double(rng.next(Int(max(1, reach.upperBound)))) }
                guard let read = FeedRead(was, on: Self.page(was, gone, high)), let row = read.row else { break }
                rows = rows.map { max(20, ($0 * Double(60 + rng.next(90)) / 100).rounded()) }
                let now = Self.places(rows)
                let page = (from: gone, to: try #require(read.gone(now)))
                let ends = Self.page(now, 0, high).reach
                try #require(page.to >= 0 && page.to <= ends.upperBound + 0.001, "seed \(seed), step \(step): it went to \(page.to) of \(ends)")
                let stays = page.to > 0.001 && page.to < ends.upperBound - 0.001
                ended += stays ? 0 : 1
                for (id, old) in was {
                    let new = try #require(now[id])
                    let part = read.part(of: id)
                    let stood = Self.words(old, new, part, page, 0)
                    for way in [0.25, 0.5, 1, 1.08] {
                        let stands = Self.words(old, new, part, page, way)
                        if id == row, stays {
                            try #require(abs(stands - stood) < 0.001, "seed \(seed), step \(step): the words went from \(stood) to \(stands)")
                        }
                        let edge = Self.between(old.above, new.above, way) - Self.between(page.from, page.to, way)
                        let high = Self.between(old.high, new.high, way)
                        if part == 1 { try #require(abs(stands + new.high - edge - high) < 0.001, "seed \(seed), step \(step): \(id) lost its last line") }
                        if part == 0 { try #require(abs(stands - edge) < 0.001, "seed \(seed), step \(step): \(id) lost its first line") }
                    }
                }
                gone = page.to
            }
        }
        #expect(ended > 40)
    }

    /// Where the first of a row's new lines is on the page, this part of the way.
    private static func words(_ old: FeedRead.Place, _ new: FeedRead.Place, _ part: Double, _ page: (from: Double, to: Double), _ way: Double) -> Double {
        between(old.above, new.above, way) + part * (between(old.high, new.high, way) - new.high) - between(page.from, page.to, way)
    }

    /// Opened and closed again, the panel left the feed two points lower each time. However often it goes to and fro, and
    /// whichever comes first, the feed stands where it stood as long as neither of its ends was in the way.
    @Test func backAtItsOldWidthAFeedStandsWhereItStood() throws {
        var rounds = 0
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let high = Double(400 + rng.next(900))
            let one = (0..<(3 + rng.next(30))).map { _ in Double(20 + rng.next(rng.pick([60, 400, 2_000]))) }
            let other = one.map { max(20, ($0 * Double(60 + rng.next(90)) / 100).rounded()) }
            let (was, now) = (Self.places(one), Self.places(other))
            let stood = Double(rng.next(Int(max(1, Self.page(was, 0, high).reach.upperBound))))
            var gone = stood
            var last: FeedRead?
            for round in 0..<3 {
                guard let goes = FeedRead(was, on: Self.page(was, gone, high), last: last), let there = goes.gone(now) else { break }
                guard there > 0, there < Self.page(now, 0, high).reach.upperBound else { break }
                let comes = try #require(FeedRead(now, on: Self.page(now, there, high), last: goes))
                gone = try #require(comes.gone(was))
                try #require(abs(gone - stood) < 0.001, "seed \(seed), round \(round): \(stood) became \(gone)")
                (last, rounds) = (comes, rounds + 1)
            }
        }
        #expect(rounds > 1_000)
    }
}
