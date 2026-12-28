import AppRules
import Testing

struct DeskSideTests {
    @Test func theSidebarGivesWayForThePaneAndComesBackAsYouLeftIt() {
        var side = DeskSide()
        side.tightens(true)
        #expect((side.shown, side.kept, side.tight) == (false, true, true))
        side.tightens(false)
        #expect((side.shown, side.kept, side.tight) == (true, true, false))
        side.shows(false)
        side.tightens(true)
        side.tightens(false)
        #expect((side.shown, side.kept) == (false, false))
    }

    @Test func aSidebarOverThePageIsAwayAgainOnceThePaneHasGoneAndComeBack() {
        var side = DeskSide()
        side.tightens(true)
        side.shows(true)
        side.tightens(true)
        #expect((side.shown, side.kept) == (true, true))
        side.tightens(false)
        side.tightens(true)
        #expect(!side.shown)
    }
}

struct DeskSidePropertyTests {
    private struct Widths: Equatable {
        let side: Double
        let lead: Double
        let pane: Double
        let page: Double

        /// How wide each column is, the same as an iPad lays them out.
        init(_ cols: DeskColumns, _ side: DeskSide, window: Double, open: Bool, dragged: (side: Double, pane: Double)) {
            let gives = open && cols.narrow(window)
            self.side = cols.sidebar(dragged: dragged.side, most: cols.sidebarMost(width: window, paneOpen: open))
            lead = DeskSide.beside(kept: side.kept, gives: gives) ? self.side : 0
            pane = cols.pane(dragged: dragged.pane, most: cols.paneMost(width: window, sidebar: lead))
            page = window - lead - (open ? pane : 0)
        }
    }

    /// Whatever comes or goes, in any window: the page hears of it once, with the width it has at the end, though the sidebar
    /// moves an update after the pane. In a narrow window neither of the two gets another width while they take turns.
    @Test func whateverComesOrGoesThePageGetsOneNewWidth() throws {
        for cols in [DeskColumns.mac, .pad] {
            for seed in 1...UInt64(500) {
                var rng = SplitMix(seed)
                var (side, window, open) = (DeskSide(), Double(744 + rng.next(756)), false)
                let dragged = (side: Double(180 + rng.next(240)), pane: Double(300 + rng.next(400)))
                var was = Widths(cols, side, window: window, open: open, dragged: dragged)
                for step in 0..<60 {
                    let at = "\(cols == .mac ? "Mac" : "iPad"), seed \(seed), step \(step), \(window) wide"
                    let turn = rng.next(5)
                    switch turn {
                    case 0, 1: open.toggle()
                    case 2, 3: side.shows(!side.shown)
                    default: window = Double(744 + rng.next(756))
                    }
                    let first = Widths(cols, side, window: window, open: open, dragged: dragged)
                    side.tightens(open && cols.narrow(window))
                    let then = Widths(cols, side, window: window, open: open, dragged: dragged)
                    try #require(first == then, "\(at): the page is sent to \(first.page), then to \(then.page)")
                    try #require((then.lead > 0) == (side.shown && !side.tight), "\(at): the sidebar is \(side), the page begins at \(then.lead)")
                    if turn < 4, cols.narrow(window) {
                        try #require((then.side, then.pane) == (was.side, was.pane), "\(at): \(was.side) and \(was.pane) became \(then.side) and \(then.pane)")
                    }
                    was = then
                }
            }
        }
    }
}
