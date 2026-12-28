import AppRules
import Testing

struct DeskSideTests {
    @Test func theListGivesWayForThePaneAndComesBackAsYouLeftIt() {
        var side = DeskSide()
        #expect((side.shown(gives: true), side.shown(gives: false)) == (false, true))
        side.shows(false, gives: false)
        #expect((side.shown(gives: true), side.shown(gives: false)) == (false, false))
    }

    @Test func aListOverThePageIsAwayAgainOnceThePaneHasGoneAndComeBack() {
        var side = DeskSide()
        side.shows(true, gives: true)
        #expect((side.shown(gives: true), side.beside(gives: true)) == (true, false))
        side.turns()
        #expect((side.shown(gives: true), side.shown(gives: false)) == (false, true))
    }

    @Test func aListYouHidStaysAwayWhenItWasOverThePageForAMoment() {
        var side = DeskSide(kept: false)
        side.shows(true, gives: true)
        side.turns()
        #expect(!side.shown(gives: false))
    }
}

struct DeskSidePropertyTests {
    /// Whatever comes or goes, in any window: the list and the pane go to their places in one update, and in a narrow window
    /// neither of the two gets another width while they take turns.
    @Test func whateverComesOrGoesTheListAndThePaneGoTogether() throws {
        for cols in [DeskColumns.mac, .pad] {
            for seed in 1...UInt64(500) {
                var rng = SplitMix(seed)
                var (side, window, open) = (DeskSide(), Double(744 + rng.next(756)), false)
                let dragged = (list: Double(180 + rng.next(240)), pane: Double(300 + rng.next(400)))
                var gives: Bool { open && cols.narrow(window) }
                var places: DeskPlaces {
                    cols.places(in: window, DeskBeside(listed: side.beside(gives: gives), paned: open, list: dragged.list, pane: dragged.pane))
                }
                var was = places
                for step in 0..<60 {
                    let at = "\(cols == .mac ? "Mac" : "iPad"), seed \(seed), step \(step), \(window) wide"
                    let gave = gives
                    let turn = rng.next(5)
                    switch turn {
                    case 0, 1: open.toggle()
                    case 2, 3: side.shows(!side.shown(gives: gives), gives: gives)
                    default: window = Double(744 + rng.next(756))
                    }
                    let first = places
                    if gave != gives { side.turns() }
                    try #require(first == places, "\(at): the page is sent to \(first.page), then to \(places.page)")
                    try #require(!(places.ahead > 0 && places.under > 0 && cols.narrow(window)), "\(at): both stand beside the page")
                    try #require(gives || (places.ahead > 0) == side.shown(gives: gives), "\(at): the list is \(side), the page begins at \(places.lead)")
                    if turn < 4, cols.narrow(window) {
                        try #require((places.list, places.pane) == (was.list, was.pane), "\(at): \(was.list) and \(was.pane) became \(places.list) and \(places.pane)")
                    }
                    was = places
                }
            }
        }
    }
}
