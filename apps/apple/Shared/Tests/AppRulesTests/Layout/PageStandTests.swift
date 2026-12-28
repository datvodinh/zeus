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

    @Test func aSidebarThatComesTellsTheLinesWhereItEnds() {
        var page = PageStand(widest: 776)
        page.stands(in: 760, of: 760)
        page.knows(500)
        #expect((page.wide, page.lines.wide) == (760, 500))
        page.steps(to: 700, of: 700)
        page.steps(to: 560, of: 560)
        #expect((page.wide, page.lines.wide) == (560, 500))
        page.stands(in: 500, of: 500)
        #expect((page.wide, page.lines.wide, page.knows) == (500, 500, false))
    }

    @Test func aPageWithRoomBesideItsMiddleOnlyMoves() {
        var page = PageStand(widest: 776)
        page.stands(in: 1_000, of: 1_200)
        page.steps(to: 900, of: 1_200)
        #expect((page.x, page.wide, page.all) == (-50, 1_000, 1_200))
        page.steps(to: 700, of: 1_200)
        #expect((page.x, page.wide, page.all) == (0, 700, 1_200))
    }
}

struct PageStandPropertyTests {
    /// Whatever comes, goes or is dragged beside a page: its middle is the middle of its room, nothing of it is cut off, and
    /// what lies under the pane begins where the pane does.
    @Test func thePageStandsInTheMiddleOfItsRoom() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let widest = Double(rng.pick([400, 600, 776]))
            var page = PageStand(widest: widest)
            var (window, pane) = (Double(700 + rng.next(900)), 0.0)
            page.stands(in: window, of: window)
            for step in 0..<80 {
                var stood = false
                switch rng.next(6) {
                case 0:
                    pane = pane > 0 ? 0 : Double(240 + rng.next(300))
                    page.stands(in: window - pane, of: window)
                    stood = true
                case 1:
                    page.stands(in: window - pane, of: window)
                    stood = true
                case 2:
                    let goal = max(600, window + Double(rng.pick([-240, 240])))
                    page.knows(goal - pane)
                    window = goal
                    page.steps(to: window - pane, of: window)
                case 3:
                    window = max(600, window + Double(rng.next(80)) - 40)
                    page.steps(to: window - pane, of: window)
                default:
                    if pane > 0 { pane = min(540, max(240, pane + Double(rng.next(60)) - 30)) }
                    page.steps(to: window - pane, of: window)
                }
                let (room, at) = (window - pane, "seed \(seed), step \(step)")
                try #require(abs(page.x + page.wide / 2 - room / 2) < 0.001, "\(at): the page is \(page.x + page.wide / 2 - room / 2) off the middle")
                try #require(page.wide == room || min(page.wide, room) >= widest, "\(at): something is cut off")
                try #require(page.under >= 0 && page.all >= page.wide, "\(at): \(page.under) lies under the pane")
                try #require(page.x != 0 || page.wide != room || page.all == window, "\(at): it ends at \(page.all), the window at \(window)")
                try #require(page.knows || page.lines.wide <= min(room, widest) + FeedLines.over, "\(at): lines of \(page.lines.wide) are cut off")
                if stood {
                    try #require(page.wide == room && page.x == 0 && page.lines.wide == min(room, widest), "\(at): it does not have its own width")
                }
            }
        }
    }
}
