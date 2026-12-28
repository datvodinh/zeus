import AppRules
import Testing

struct FeedReadTests {
    private static let page = 800.0

    private func reads(_ rows: [String: (below: Double, high: Double)], left: Double) -> FeedRead? {
        FeedRead(rows.mapValues { FeedRide.Place(below: $0.below, high: $0.high) }, left: left, page: Self.page)
    }

    @Test func youReadTheRowThatCoversTheMiddle() {
        let rows = ["over": (below: 1_000.0, high: 300.0), "read": (below: 688, high: 400), "under": (below: 276, high: 276)]
        #expect(reads(rows, left: 0)?.id == "read")
        #expect(reads(rows, left: 200)?.id == "read")
        #expect(reads(rows, left: 300)?.id == "over")
        #expect(reads(["low": (below: 300, high: 300)], left: 0) == nil)
    }

    @Test func aRowThatIsAllOnThePageKeepsItsFirstLine() throws {
        let read = try #require(reads(["read": (below: 900, high: 200)], left: 400))
        #expect(read.stands(high: 200) == 500)
        #expect(read.stands(high: 260) == 500)
    }

    @Test func oneThatBeganAboveThePageKeepsTheLineInTheMiddle() throws {
        let read = try #require(reads(["read": (below: 1_400, high: 2_000)], left: 0))
        #expect(read.stands(high: 2_000) == 1_400)
        #expect(read.stands(high: 2_200) == 1_500)
    }

    @Test func aRowAsHighAsItsRoomHasNoPointToBringItBy() throws {
        let read = try #require(reads(["read": (below: 800, high: 780)], left: 0))
        #expect(read.anchor(high: 780, room: 780) == nil)
        #expect(read.anchor(high: 700, room: 780) != nil)
    }
}

/// With the panel open, what you had been reading stood 47 points lower (1.33.1): the lines that came above it had pushed it
/// down. Whatever comes or goes in the rows of a feed, the one you read is brought back to its height.
struct FeedReadPropertyTests {
    private static let gap = 14.0

    private static func places(_ rows: [Double]) -> [String: FeedRide.Place] {
        var low = 0.0
        var all: [String: FeedRide.Place] = [:]
        for (row, high) in rows.enumerated() {
            all["\(row)"] = FeedRide.Place(below: low + high, high: high)
            low += high + gap
        }
        return all
    }

    @Test func whatYouReadKeepsItsPlaceWhateverLinesComeAndGo() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let page = Double(400 + rng.next(900))
            let room = page - Double(rng.next(90))
            var rows = (0..<(3 + rng.next(30))).map { _ in Double(20 + rng.next(rng.pick([60, 400, 2_000]))) }
            for step in 0..<20 {
                let places = Self.places(rows)
                let all = places.values.map(\.below).max() ?? 0
                let left = Double(rng.next(Int(max(1, all - page))))
                guard all > page / 2 else { break }
                let read = try #require(FeedRead(places, left: left, page: page), "seed \(seed), step \(step): nothing is read")
                let was = try #require(places[read.id])
                let (top, foot) = (was.below - left, was.under - left)
                try #require(top >= page / 2 && foot <= page / 2 + Self.gap, "seed \(seed), step \(step): it stands from \(foot) to \(top) on \(page)")
                rows = rows.map { max(20, ($0 * Double(60 + rng.next(90)) / 100).rounded()) }
                let now = try #require(Self.places(rows)[read.id])
                guard let anchor = read.anchor(high: now.high, room: room) else { continue }
                let stands = room - anchor * (room - now.high)
                if top <= page {
                    try #require(abs(stands - top) < 0.001, "seed \(seed), step \(step): its first line went from \(top) to \(stands)")
                } else {
                    let (before, after) = ((top - page / 2) / was.high, (stands - page / 2) / now.high)
                    try #require(abs(before - after) < 0.001, "seed \(seed), step \(step): the middle was at \(before) of it and is at \(after)")
                }
            }
        }
    }
}
