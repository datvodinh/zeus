import AppRules
import Testing

/// Going back from a file, the messages of the chat beside it lay over each other for a moment: the page counts whole
/// points and had not heard of a first step of 0.6. However small a step is, whoever hears of it first and however often
/// it puts its guesses right, no row goes on a way until the width has come to rest. After that they go again.
struct FeedWidthPropertyTests {
    private static let runs = 1_000

    @Test func noRowGoesOnAWayWhileItsFeedGetsWiderOrNarrower() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var width = FeedWidth()
            var wide = Double(400 + rng.next(500))
            var time = Double(rng.next(100_000)) / 1_000
            let rides = { FeedLaying.rides(ends: true, moving: false, still: width.left(at: time) > 0, rests: true) }
            for _ in 0..<8 { width.takes(wide, at: time) }
            try #require(rides(), "seed \(seed): the first width it hears of is none that changed")
            for step in 0..<(1 + rng.next(40)) {
                let was = wide.rounded()
                let by = Double(1 + rng.next(rng.next(2) == 0 ? 10 : 400)) / 10
                wide = max(1, wide + (rng.next(2) == 0 ? by : -by))
                for pass in 0..<(1 + rng.next(3)) {
                    let (rows, page) = (1 + rng.next(20), rng.next(21))
                    for row in 0..<rows {
                        if row == page, wide.rounded() != was { width.turns(at: time) }
                        width.takes(wide, at: time)
                        try #require(!rides(), "seed \(seed), step \(step), pass \(pass): row \(row) of \(rows) goes on a way")
                    }
                    time += 0.002
                }
                time += Double(rng.next(FeedLaying.holdMs - 10)) / 1_000
            }
            time += Double(FeedLaying.holdMs) / 1_000 + 0.001
            for _ in 0..<8 { width.takes(wide, at: time) }
            try #require(rides(), "seed \(seed): at rest what comes moves the rows as before")
        }
    }

    @Test func aFeedYouMoveYourselfHasNoWidthToWaitFor() {
        var width = FeedWidth()
        width.takes(700, at: 1)
        width.takes(710, at: 2)
        #expect(width.left(at: 2.1) > 0)
        width.lets()
        #expect(width.left(at: 2.1) == 0)
        width.takes(710, at: 2.2)
        #expect(width.left(at: 2.2) == 0)
    }
}
