import AppRules
import Testing

struct PageRateTests {
    @Test func aPageThatGetsSlowKeepsEveryFrame() {
        #expect(PageRate.frames(asked: 60, moves: true, screen: 120) == 120)
        #expect(PageRate.frames(asked: 30, moves: true, screen: 60) == 60)
        #expect(PageRate.frames(asked: 60, moves: true, screen: 60) == 60)
    }

    @Test func atRestItIsAsAskedFor() {
        #expect(PageRate.frames(asked: 60, moves: false, screen: 120) == 60)
        #expect(PageRate.frames(asked: 0, moves: false, screen: 120) == 0)
    }
}

struct PageRatePropertyTests {
    @Test func noFrameIsLeftOutOnTheWay() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let screen = Float(rng.pick([60, 75, 120, 144, 240]))
            let asked = Float(rng.next(241))
            let moving = PageRate.frames(asked: asked, moves: true, screen: screen)
            try #require(moving == 0 || moving >= screen, "seed \(seed): \(asked) of \(screen) leaves frames out")
            try #require((moving == 0) == (asked == 0), "seed \(seed): no wish stays none")
            try #require(moving >= asked, "seed \(seed): nobody gets less than was asked for")
            try #require(PageRate.frames(asked: asked, moves: false, screen: screen) == asked, "seed \(seed): a page at rest changes nothing")
        }
    }
}
