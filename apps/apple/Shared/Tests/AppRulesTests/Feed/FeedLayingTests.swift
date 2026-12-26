import AppRules
import Testing

/// A feed opens on its end: a short one is laid out whole, and a feed settles there only until you touch it.
struct FeedLayingTests {
    @Test func aShortFeedOpensWholeAndALongOneLazy() {
        for rows in [0, 5, FeedLaying.whole] { #expect(!FeedLaying.lazy(rows: rows, was: nil)) }
        for rows in [FeedLaying.whole + 1, 2000] { #expect(FeedLaying.lazy(rows: rows, was: nil)) }
    }

    @Test func aFeedThatGrowsIsRebuiltAtMostOnce() {
        var lazy = FeedLaying.lazy(rows: 0, was: nil)
        var flips: [Int] = []
        for rows in 1...400 {
            let now = FeedLaying.lazy(rows: rows, was: lazy)
            if now != lazy { flips.append(rows) }
            lazy = now
        }
        #expect(flips == [FeedLaying.most + 1])
        #expect(FeedLaying.lazy(rows: 3, was: true))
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
        #expect(FeedLaying.looksMs.allSatisfy { $0 > 0 && $0 < FeedLaying.settleMs && $0.isMultiple(of: FeedLaying.tickMs) })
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

    @Test func theArrowSaysNewOnlyOnceMoreCameWhileYouReadFurtherUp() {
        #expect(FeedLaying.fresh(near: false, was: 30, now: 31))
        #expect(!FeedLaying.fresh(near: false, was: 30, now: 30))
        #expect(!FeedLaying.fresh(near: false, was: 30, now: 29))
        #expect(!FeedLaying.fresh(near: true, was: 30, now: 31))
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

    @Test func aFeedLeavesItsEndOnlyWhenYouTakeItAway() {
        #expect(FeedLaying.stays(near: true, left: 900, taken: false))
        #expect(!FeedLaying.stays(near: true, left: 900, taken: true))
        #expect(!FeedLaying.stays(near: false, left: 900, taken: false))
        #expect(FeedLaying.stays(near: false, left: 80, taken: true))
    }

    @Test func theArrowWantsMostOfAScreenAndNeverLessThan240() {
        #expect(!FeedLaying.far(left: 438, room: 730))
        #expect(FeedLaying.far(left: 439, room: 730))
        #expect(!FeedLaying.far(left: 240, room: 200))
        #expect(FeedLaying.far(left: 241, room: 200))
        #expect(!FeedLaying.far(left: 240, room: 0))
    }

    @Test func aFeedIsAsHighAsThePageAndKeepsThatUnderTheKeyboard() {
        #expect(FeedLaying.least(was: 0, page: 671, keyboard: 0, rests: true) == 671)
        #expect(FeedLaying.least(was: 671, page: 377, keyboard: 328, rests: false) == 671)
        #expect(FeedLaying.least(was: 671, page: 315, keyboard: 328, rests: true) == 671)
        #expect(FeedLaying.least(was: 671, page: 609, keyboard: 0, rests: false) == 671)
        #expect(FeedLaying.least(was: 671, page: 609, keyboard: 0, rests: true) == 609)
        #expect(FeedLaying.least(was: 609, page: 671, keyboard: 0, rests: false) == 671)
        #expect(FeedLaying.least(was: 0, page: 315, keyboard: 328, rests: true) == 643)
    }

    @Test func aFeedComesToRestOnceItsRowsKeepTheirPlaces() {
        let (open, laid) = (FeedLaying.restsMs, FeedLaying.laidMs)
        #expect(!FeedLaying.rests(sinceOpenMs: 0, sinceLaidMs: 0))
        #expect(!FeedLaying.rests(sinceOpenMs: open - 1, sinceLaidMs: laid))
        #expect(!FeedLaying.rests(sinceOpenMs: open, sinceLaidMs: laid - 1))
        #expect(FeedLaying.rests(sinceOpenMs: open, sinceLaidMs: laid))
        #expect(FeedLaying.rests(sinceOpenMs: FeedLaying.settleMs, sinceLaidMs: 0))
    }

    @Test func rowsSlideOnlyInAFeedAtRestOnItsEnd() {
        #expect(FeedLaying.rides(near: true, moving: false, still: false, rests: true))
        #expect(!FeedLaying.rides(near: false, moving: false, still: false, rests: true))
        #expect(!FeedLaying.rides(near: true, moving: true, still: false, rests: true))
        #expect(!FeedLaying.rides(near: true, moving: false, still: true, rests: true))
        #expect(!FeedLaying.rides(near: true, moving: false, still: false, rests: false))
    }

    @Test func aRowGoesAllOfItsWayUnlessSomethingLongComesByItself() {
        #expect(FeedLaying.way(40, yours: false) == 40)
        #expect(FeedLaying.way(700, yours: false) == FeedLaying.rideMost)
        #expect(FeedLaying.way(700, yours: true) == 700)
        #expect(FeedLaying.way(-700, yours: false) == -700)
    }

    @Test func theKeyboardTakesAFeedAlongOnlyFromItsEnd() {
        let open = FeedLaying.restsMs
        #expect(FeedLaying.follows(near: true, moving: false, still: false, sinceOpenMs: open))
        #expect(!FeedLaying.follows(near: false, moving: false, still: false, sinceOpenMs: open))
        #expect(!FeedLaying.follows(near: true, moving: true, still: false, sinceOpenMs: open))
        #expect(!FeedLaying.follows(near: true, moving: false, still: true, sinceOpenMs: open))
        #expect(!FeedLaying.follows(near: true, moving: false, still: false, sinceOpenMs: open - 1))
    }
}
