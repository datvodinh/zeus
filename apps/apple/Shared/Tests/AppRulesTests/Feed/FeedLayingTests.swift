import AppRules
import Testing

/// A feed opens on its end: a short one is laid out whole, and a feed settles there only until you touch it.
struct FeedLayingTests {
    @Test func aShortFeedOpensWholeAndALongOneLazy() {
        #expect(!FeedLaying.lazy(rows: 0, was: nil))
        #expect(!FeedLaying.lazy(rows: 5, was: nil))
        #expect(!FeedLaying.lazy(rows: FeedLaying.whole, was: nil))
        #expect(FeedLaying.lazy(rows: FeedLaying.whole + 1, was: nil))
        #expect(FeedLaying.lazy(rows: 2000, was: nil))
    }

    @Test func aWholeFeedTurnsLazyOnlyPastTheMost() {
        #expect(!FeedLaying.lazy(rows: FeedLaying.whole + 1, was: false))
        #expect(!FeedLaying.lazy(rows: FeedLaying.most, was: false))
        #expect(FeedLaying.lazy(rows: FeedLaying.most + 1, was: false))
    }

    @Test func aLazyFeedNeverTurnsBack() {
        for rows in [0, 1, FeedLaying.whole, FeedLaying.most, 5000] {
            #expect(FeedLaying.lazy(rows: rows, was: true))
        }
    }

    @Test func growingRowByRowRebuildsTheStackAtMostOnce() {
        var lazy = FeedLaying.lazy(rows: 0, was: nil)
        var flips = 0
        for rows in 1...400 {
            let now = FeedLaying.lazy(rows: rows, was: lazy)
            if now != lazy { flips += 1 }
            lazy = now
        }
        #expect(flips == 1)
        #expect(lazy)
    }

    @Test func itSettlesOnlyWhileOpeningAndUntouched() {
        #expect(FeedLaying.settle(touched: false, revealing: false, sinceOpenMs: 0, done: 0))
        #expect(FeedLaying.settle(touched: false, revealing: false, sinceOpenMs: FeedLaying.settleMs - 1, done: FeedLaying.settles - 1))
        #expect(!FeedLaying.settle(touched: true, revealing: false, sinceOpenMs: 10, done: 0))
        #expect(!FeedLaying.settle(touched: false, revealing: true, sinceOpenMs: 10, done: 0))
        #expect(!FeedLaying.settle(touched: false, revealing: false, sinceOpenMs: FeedLaying.settleMs, done: 0))
        #expect(!FeedLaying.settle(touched: false, revealing: false, sinceOpenMs: 10, done: FeedLaying.settles))
        #expect(!FeedLaying.settle(touched: false, revealing: false, sinceOpenMs: -5, done: 0))
    }

    @Test func itLooksAgainOnlyWhileItStillSettles() {
        #expect(!FeedLaying.looksMs.isEmpty)
        #expect(FeedLaying.looksMs == FeedLaying.looksMs.sorted())
        #expect(FeedLaying.looksMs.allSatisfy { $0 > 0 && $0 < FeedLaying.settleMs })
        #expect(FeedLaying.looksMs.count < FeedLaying.settles)
    }

    @Test func aFeedWithNothingOfItOnScreenIsAdrift() {
        #expect(FeedLaying.adrift(content: 900, top: 900, bottom: 1700))
        #expect(FeedLaying.adrift(content: 900, top: 2400, bottom: 3200))
        #expect(FeedLaying.adrift(content: 900, top: -800, bottom: 0))
        #expect(!FeedLaying.adrift(content: 900, top: 100, bottom: 900))
        #expect(!FeedLaying.adrift(content: 900, top: 899, bottom: 1699))
        #expect(!FeedLaying.adrift(content: 900, top: -40, bottom: 760))
        #expect(!FeedLaying.adrift(content: 0, top: 0, bottom: 800))
    }

    @Test func aFeedAtItsEndIsNearAndNotFar() {
        #expect(FeedLaying.near(left: -12))
        #expect(!FeedLaying.far(left: -12, room: 730))
        #expect(FeedLaying.near(left: 0))
        #expect(FeedLaying.near(left: 80))
        #expect(!FeedLaying.near(left: 81))
    }

    @Test func aFeedAtItsEndStaysThereWhileItsWidthChangesUnlessSomethingElseMovesIt() {
        #expect(FeedLaying.holds(near: true, moving: false, revealing: false, unfolding: false))
        #expect(!FeedLaying.holds(near: false, moving: false, revealing: false, unfolding: false))
        #expect(!FeedLaying.holds(near: true, moving: true, revealing: false, unfolding: false))
        #expect(!FeedLaying.holds(near: true, moving: false, revealing: true, unfolding: false))
        #expect(!FeedLaying.holds(near: true, moving: false, revealing: false, unfolding: true))
    }

    @Test func aFeedThatNobodyMovedGoesBackToItsEnd() {
        #expect(FeedLaying.strays(near: true, moving: false, still: false, touched: false, left: 900))
        #expect(!FeedLaying.strays(near: true, moving: false, still: false, touched: false, left: 80))
        #expect(!FeedLaying.strays(near: false, moving: false, still: false, touched: false, left: 900))
        #expect(!FeedLaying.strays(near: true, moving: true, still: false, touched: false, left: 900))
        #expect(!FeedLaying.strays(near: true, moving: false, still: true, touched: false, left: 900))
        #expect(!FeedLaying.strays(near: true, moving: false, still: false, touched: true, left: 900))
        #expect(FeedLaying.strayMs > 460)
    }

    @Test func theArrowWantsMostOfAScreenAndNeverLessThan240() {
        #expect(!FeedLaying.far(left: 438, room: 730))
        #expect(FeedLaying.far(left: 439, room: 730))
        #expect(!FeedLaying.far(left: 240, room: 200))
        #expect(FeedLaying.far(left: 241, room: 200))
        #expect(!FeedLaying.far(left: 240, room: 0))
    }

    @Test func rowsSlideOnlyInAFeedAtRestOnItsEnd() {
        let open = FeedLaying.restsMs
        #expect(FeedLaying.rides(near: true, moving: false, still: false, sinceOpenMs: open))
        #expect(!FeedLaying.rides(near: false, moving: false, still: false, sinceOpenMs: open))
        #expect(!FeedLaying.rides(near: true, moving: true, still: false, sinceOpenMs: open))
        #expect(!FeedLaying.rides(near: true, moving: false, still: true, sinceOpenMs: open))
        #expect(!FeedLaying.rides(near: true, moving: false, still: false, sinceOpenMs: open - 1))
    }
}
