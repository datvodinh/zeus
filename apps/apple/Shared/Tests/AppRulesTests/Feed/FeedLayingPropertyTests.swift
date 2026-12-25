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

    /// A long chat opened far above its end when another project was on screen before it: its rows got their heights
    /// while the page still moved in. Whatever the rows do, a feed at rest that nobody touched ends at its end, goes
    /// there in one move, and a touched one is left where it stands.
    @Test func aFeedNobodyTouchedComesToRestAtItsEnd() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var touched = false
            var left = 0.0
            for step in 0..<60 {
                if rng.next(40) == 0 { touched = true }
                if rng.next(3) == 0 { left = max(0, left + Double(rng.next(6_000)) - 2_000) }
                let moving = rng.next(6) == 0
                let still = rng.next(6) == 0
                let strays = { FeedLaying.strays(near: true, moving: moving, still: still, touched: touched, left: left) }
                let goes = strays()
                if goes {
                    try #require(!touched && !moving && !still, "seed \(seed), step \(step): it went to its end on its own under a hand")
                    left = 0
                }
                try #require(!strays(), "seed \(seed), step \(step): it would go to its end again and again")
                if !touched, !moving, !still { try #require(FeedLaying.near(left: left), "seed \(seed), step \(step): at rest \(left) from its end") }
            }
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

    /// The arrow stayed up over a long chat that opened at its end (1.5.1). Where a feed stands is a rule of its
    /// numbers: at or past its end it is near and never far, far is never near, and moving toward the end turns
    /// neither answer the wrong way.
    @Test func aFeedIsFarOnlyWellAwayFromItsEnd() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let room = Double(rng.next(1_400))
            let left = Double(rng.next(6_000)) - 400
            let far = FeedLaying.far(left: left, room: room)
            let near = FeedLaying.near(left: left)
            try #require(!(far && near), "seed \(seed): \(left) from its end in \(room) is both near and far")
            if left <= 0 { try #require(near && !far, "seed \(seed): at its end, \(left), in \(room)") }
            let closer = left - Double(rng.next(500))
            if !far { try #require(!FeedLaying.far(left: closer, room: room), "seed \(seed): closer, \(closer), turned far") }
            if near { try #require(FeedLaying.near(left: closer), "seed \(seed): closer, \(closer), stopped being near") }
        }
    }
}
