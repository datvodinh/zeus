import AppRules
import Testing

/// The older rows of a long chat: a height that turns out different from its guess moves nothing on screen.
struct FeedShelfTests {
    private typealias Shelf = FeedShelf<Int>

    private func shelf(_ count: Int = 10, high: Double = 100, gap: Double = 10) -> Shelf {
        var shelf = Shelf(gap: gap)
        shelf.takes(Array(0..<count)) { _ in high }
        return shelf
    }

    @Test func rowsStandUnderEachOther() {
        let shelf = shelf(3)
        #expect(shelf.room == 320 && shelf.whole == 320 && shelf.slack == 0)
        #expect((0..<3).map(shelf.top) == [0, 110, 220])
        #expect(self.shelf(0).room == 0)
        #expect(self.shelf(1).room == 100)
    }

    @Test func aRowAboveTheScreenTakesNoRoomFromWhatShows() {
        var shelf = shelf()
        shelf.holds(.init(low: 0, high: 300))
        let was = shelf.top(8)
        shelf.learns([(at: 3, high: 260)])
        #expect(shelf.top(8) == was && shelf.room == 1_090)
        #expect(shelf.top(3) == 330 - 160, "it grows upwards")
        #expect(shelf.slack == -160)
        shelf.settles()
        #expect(shelf.room == 1_250 && shelf.slack == 0 && shelf.top(0) == 0)
    }

    @Test func aRowOnScreenThatGrowsPushesDownWhatIsBelowIt() {
        var shelf = shelf()
        shelf.holds(.init(low: 0, high: 300))
        let was = (7..<10).map(shelf.top)
        shelf.learns([(at: 8, high: 150)])
        #expect((7..<10).map(shelf.top) == [was[0], was[1], was[2] + 50])
        #expect(shelf.room == 1_140 && shelf.slack == 0)
    }

    @Test func whatIsBelowTheRowsHoldsThemWhenNoneShows() {
        var shelf = shelf()
        shelf.holds(.init(low: -900, high: -100))
        shelf.learns([(at: 9, high: 400), (at: 0, high: 20)])
        #expect(shelf.room == 1_090)
        shelf.takes(Array(0..<12)) { _ in 100 }
        #expect(shelf.room == 1_090, "two more went over to these rows from those under them")
    }

    @Test func aRowThatCameOrWentAboveMovesNothing() {
        var shelf = shelf()
        shelf.holds(.init(low: 0, high: 300))
        let was = shelf.top(8)
        shelf.takes([-2, -1] + Array(0..<10).filter { $0 != 4 }) { _ in 77 }
        #expect(shelf.ids[9] == 8 && shelf.top(9) == was)
        shelf.takes([9]) { _ in 77 }
        #expect(shelf.top(0) == was + 110, "the held row went, the next one keeps its place")
    }

    @Test func anotherWidthMakesHeightsGuessesAgain() {
        var shelf = shelf()
        shelf.widens(to: 400)
        shelf.learns([(at: 9, high: 200)])
        #expect(shelf.isSure(9))
        shelf.holds(.init(low: 0, high: 100))
        let was = shelf.top(9)
        shelf.widens(to: 800)
        #expect(!shelf.isSure(9) && shelf.top(9) == was)
        #expect(shelf.room == was + 100)
    }

    @Test func whatShowsIsDrawnAtOnceAndTheRestRowByRow() {
        var shelf = shelf(100)
        shelf.draws(.init(low: 1_100, high: 1_400), ahead: 300)
        #expect(shelf.drawn == 86..<91, "three that show and one more at each end")
        while shelf.draws(.init(low: 1_100, high: 1_400), ahead: 300) {}
        #expect(shelf.drawn == 84..<93)
        shelf.draws(.init(low: 1_500, high: 1_800), ahead: 300)
        #expect(shelf.drawn == 82..<92, "what shows came, one more above it, and the row twice as far away went")
        shelf.draws(.init(low: 9_000, high: 9_300), ahead: 300)
        #expect(shelf.drawn == 14..<20, "far away the stretch begins anew")
        shelf.draws(.init(low: -2_000, high: -1_000), ahead: 300)
        #expect(shelf.drawn.isEmpty)
    }

    @Test func heightsAreLearnedFromTheScreenUpwards() {
        var shelf = shelf(100)
        shelf.draws(.init(low: 0, high: 300), ahead: 0)
        #expect(shelf.unsure(within: 3) == shelf.drawn.lowerBound - 1)
        shelf.learns((shelf.drawn.lowerBound - 3..<shelf.drawn.lowerBound).map { (at: $0, high: 50) })
        #expect(shelf.unsure(within: 3) == nil)
        #expect(shelf.unsure(within: 4) == shelf.drawn.lowerBound - 4)
    }
}
