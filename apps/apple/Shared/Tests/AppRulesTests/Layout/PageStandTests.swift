import AppRules
import Testing

struct PageStandTests {
    @Test func aPaneThatComesLiesOverThePageAndLeavesItsWidth() {
        var page = PageStand(widest: 776)
        page.stands(in: 1_000, of: 1_000)
        #expect((page.all, page.wide, page.under) == (1_000, 1_000, 0))
        page.stands(in: 640, of: 1_000)
        #expect((page.x, page.all, page.wide, page.under) == (0, 1_000, 640, 360))
        #expect(page.lines.wide == 640)
    }

    @Test func soDoesAListAtItsOtherEnd() {
        var page = PageStand(widest: 776)
        page.stands(in: 900, of: 900)
        page.stands(in: 640, ahead: 260, of: 900)
        #expect((page.x, page.all, page.ahead, page.wide, page.under) == (0, 900, 260, 640, 0))
        page.stands(in: 300, ahead: 260, of: 900)
        #expect((page.all, page.ahead, page.under, page.lines.wide) == (900, 260, 340, 300))
    }

    @Test func aPageWithRoomBesideItsMiddleOnlyMoves() {
        var page = PageStand(widest: 776)
        page.stands(in: 1_000, of: 1_200)
        page.steps(to: 900, of: 1_200)
        #expect((page.x, page.wide, page.all) == (-50, 1_000, 1_200))
        page.steps(to: 700, of: 1_200)
        #expect((page.x, page.wide, page.all) == (0, 700, 1_200))
    }

    @Test func theEdgeOfTheListMovesItByHalf() {
        var page = PageStand(widest: 776)
        page.stands(in: 1_000, ahead: 260, of: 1_260)
        page.steps(to: 960, ahead: 300, of: 1_260)
        #expect((page.x, page.wide, page.ahead) == (20, 1_000, 260))
        page.stands(in: 960, ahead: 300, of: 1_260)
        #expect((page.x, page.wide, page.ahead) == (0, 960, 300))
    }
}

struct PageStandPropertyTests {
    /// Whatever comes, goes or is dragged beside a page: its middle is the middle of what shows of its room, nothing of it is
    /// cut off, and what lies under the list and the pane ends and begins where they do.
    @Test func thePageStandsInTheMiddleOfItsRoom() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let widest = Double(rng.pick([400, 600, 776]))
            var page = PageStand(widest: widest)
            var (all, list, pane) = (Double(900 + rng.next(900)), 0.0, 0.0)
            var room: Double { all - list - pane }
            page.stands(in: room, of: all)
            for step in 0..<80 {
                var stood = false
                switch rng.next(6) {
                case 0:
                    pane = pane > 0 ? 0 : Double(240 + rng.next(300))
                    stood = true
                case 1:
                    list = list > 0 ? 0 : Double(220 + rng.next(120))
                    stood = true
                case 2: stood = true
                case 3: all = max(900, all + Double(rng.next(80)) - 40)
                case 4: if list > 0 { list = min(340, max(220, list + Double(rng.next(60)) - 30)) }
                default: if pane > 0 { pane = min(540, max(240, pane + Double(rng.next(60)) - 30)) }
                }
                if stood { page.stands(in: room, ahead: list, of: all) } else { page.steps(to: room, ahead: list, of: all) }
                let at = "seed \(seed), step \(step)"
                let off = page.x + page.ahead + page.wide / 2 - list - room / 2
                try #require(abs(off) < 0.001, "\(at): the page is \(off) off the middle")
                try #require(page.wide == room || min(page.wide, room) >= widest, "\(at): something is cut off")
                try #require(page.under >= 0 && page.all >= page.ahead + page.wide, "\(at): \(page.under) lies under the pane")
                try #require(page.x != 0 || page.wide != room || page.all == all, "\(at): it ends at \(page.all), its room at \(all)")
                try #require(page.lines.wide <= min(room, widest) + FeedLines.over, "\(at): lines of \(page.lines.wide) are cut off")
                if stood {
                    try #require((page.wide, page.ahead, page.x) == (room, list, 0), "\(at): it does not have its own width")
                    try #require(page.lines.wide == min(room, widest), "\(at): it does not have its own lines")
                }
            }
        }
    }
}
