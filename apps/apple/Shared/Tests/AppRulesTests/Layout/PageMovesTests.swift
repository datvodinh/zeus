import AppRules
import Testing

struct PageMovesTests {
    @Test func aPageWithRoomBesideItsMiddleOnlyMoves() {
        #expect(PageMoves.only(page: 1000, room: 900, widest: 776))
        #expect(PageMoves.only(page: 900, room: 1000, widest: 776))
        #expect(!PageMoves.only(page: 900, room: 770, widest: 776))
        #expect(!PageMoves.only(page: 770, room: 900, widest: 776))
        #expect(!PageMoves.only(page: 900, room: 900, widest: 776))
        #expect(!PageMoves.only(page: 900, room: 800, widest: .infinity))
    }

    @Test func aNewPageIsLaidOut() { #expect(!PageMoves.only(page: 0, room: 600, widest: 0)) }
}

struct PageMovesPropertyTests {
    /// The edge beside a page moves, and rests now and then.
    @Test func allOfAPageShowsWhereverTheEdgeIs() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let widest = Double(rng.pick([1, 400, 600, 776]))
            var (room, page) = (Double(rng.next(1200)), 0.0)
            for _ in 0..<80 {
                if rng.next(8) == 0 { page = room } else { room = max(0, room + Double(rng.pick([-60, -20, -4, -1, 1, 4, 20, 60]))) }
                if PageMoves.only(page: page, room: room, widest: widest) {
                    try #require(room >= widest && page >= widest, "seed \(seed): something on the page is cut off")
                } else {
                    try #require(page == 0 || page == room || min(page, room) < widest, "seed \(seed): the page is laid out for nothing")
                    page = room
                }
            }
        }
    }
}
