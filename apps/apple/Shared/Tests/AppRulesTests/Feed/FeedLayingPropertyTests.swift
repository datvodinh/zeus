import AppRules
import Testing

/// A thread opened on an empty page, or with its last lines behind the message box (PR 233 and the one after it):
/// the feed was placed once, before its rows and the box under it had their sizes. While a feed opens every change
/// moves it to its end, at most `settles` times and never after a touch; it is adrift exactly when none of it shows.
struct FeedLayingPropertyTests {
    private static let runs = 1_000

    @Test func aFeedKeepsToItsEndWhileItOpensAndNeverAfterATouch() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var touched = false
            var done = 0
            var at = 0
            var moved: [Int] = []
            for step in 0..<60 {
                at += rng.next(120)
                if rng.next(25) == 0 { touched = true }
                let revealing = rng.next(10) == 0
                let moves = FeedLaying.settle(touched: touched, revealing: revealing, sinceOpenMs: at, done: done)
                if touched || revealing || at >= FeedLaying.settleMs {
                    try #require(!moves, "seed \(seed), step \(step): it moved after a touch, a search or its opening")
                } else {
                    try #require(moves == (done < FeedLaying.settles), "seed \(seed), step \(step): a change while it opens moves it")
                }
                if moves {
                    done += 1
                    moved.append(at)
                }
            }
            try #require(done <= FeedLaying.settles, "seed \(seed): it moved \(done) times")
            try #require(moved.allSatisfy { $0 < FeedLaying.settleMs }, "seed \(seed): it moved at \(moved)")
        }
    }

    @Test func aFeedIsAdriftExactlyWhenNoneOfItShows() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let content = Double(rng.next(4_000))
            let top = Double(rng.next(8_000)) - 2_000
            let bottom = top + Double(1 + rng.next(1_200))
            let shows = top < content && bottom > 0
            let adrift = FeedLaying.adrift(content: content, top: top, bottom: bottom)
            try #require(adrift == (content > 0 && !shows), "seed \(seed): content \(content), on screen \(top) to \(bottom)")
        }
    }
}

private struct SplitMix {
    private var state: UInt64

    init(_ seed: UInt64) { state = seed }

    mutating func next() -> UInt64 {
        state &+= 0x9E37_79B9_7F4A_7C15
        var z = state
        z = (z ^ (z >> 30)) &* 0xBF58_476D_1CE4_E5B9
        z = (z ^ (z >> 27)) &* 0x94D0_49BB_1331_11EB
        return z ^ (z >> 31)
    }

    mutating func next(_ bound: Int) -> Int { Int(next() % UInt64(bound)) }
}
