import AppRules
import Testing

/// A feed opens on its end: its last rows are laid out whole, and it settles there only until you touch it.
struct FeedLayingTests {
    @Test func aShortFeedIsLaidOutWhole() {
        for rows in [0, 5, FeedLaying.whole] {
            #expect(FeedLaying.cut(rows: rows, was: nil, atEnd: true) { _ in 90 } == 0)
        }
    }

    @Test func ofALongOneTheRowsThatFillAScreenAre() {
        #expect(FeedLaying.cut(rows: 2000, was: nil, atEnd: true) { _ in 4 } == 2000 - FeedLaying.screen / 4)
        #expect(FeedLaying.cut(rows: 2000, was: nil, atEnd: true) { _ in 0 } == 2000 - FeedLaying.screen / 2)
        #expect(FeedLaying.cut(rows: 2000, was: nil, atEnd: true) { $0 == 1999 ? 500 : 2 } == 1999)
    }

    @Test func theyStayWhereTheyBeganUntilTooManyAreWhole() {
        #expect(FeedLaying.cut(rows: FeedLaying.most, was: 0, atEnd: true) { _ in 4 } == 0)
        #expect(FeedLaying.cut(rows: 100, was: 100 - FeedLaying.most, atEnd: true) { _ in 4 } == 100 - FeedLaying.most)
        #expect(FeedLaying.cut(rows: 101, was: 100 - FeedLaying.most, atEnd: true) { _ in 4 } == 101 - FeedLaying.screen / 4)
    }

    @Test func awayFromTheEndNoRowIsBuiltAnew() {
        #expect(FeedLaying.cut(rows: 900, was: 20, atEnd: false) { _ in 4 } == 20)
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

    /// An iPhone's page is 760 high under its header, the box takes 87 of it, and 442 once the keyboard is up.
    @Test func aFeedThatFitsIsLeftToSwiftUIWhenTheKeyboardComesAndGoes() {
        #expect(!FeedLaying.glides(high: 300, page: 760, was: 87, low: 442, keyboard: 327))
        #expect(!FeedLaying.glides(high: 300, page: 760, was: 442, low: 87, keyboard: 0))
        #expect(FeedLaying.glides(high: 2_000, page: 760, was: 87, low: 442, keyboard: 327))
        #expect(FeedLaying.glides(high: 2_000, page: 760, was: 442, low: 87, keyboard: 0))
    }

    @Test func oneThatFitsOnlyWithoutTheKeyboardGoesUpAsOneThatDoesNot() {
        #expect(FeedLaying.glides(high: 500, page: 760, was: 87, low: 105, keyboard: 327))
        #expect(FeedLaying.glides(high: 500, page: 760, was: 105, low: 442, keyboard: 327))
        #expect(!FeedLaying.glides(high: 500, page: 760, was: 442, low: 424, keyboard: 0))
        #expect(!FeedLaying.glides(high: 500, page: 760, was: 424, low: 87, keyboard: 0))
        #expect(!FeedLaying.glides(high: 500, page: 760, was: 87, low: 130, keyboard: 0))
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
