import AppRules
import Testing

struct DeskSideTests {
    private func projects(_ side: DeskSide, gives: Bool) -> Bool { side.shown(on: .projects, gives: gives) }

    @Test func theProjectsGiveWayForThePaneAndComeBackAsYouLeftThem() {
        var side = DeskSide()
        #expect((projects(side, gives: true), projects(side, gives: false)) == (false, true))
        side.shows(false, gives: false)
        #expect((projects(side, gives: true), projects(side, gives: false)) == (false, false))
    }

    @Test func aListOverThePageIsAwayAgainOnceThePaneHasGoneAndComeBack() {
        var side = DeskSide()
        side.shows(true, gives: true)
        #expect((projects(side, gives: true), side.beside(on: .projects, gives: true)) == (true, false))
        side.turns()
        #expect((projects(side, gives: true), projects(side, gives: false)) == (false, true))
    }

    @Test func aListYouHidStaysAwayWhenItWasOverThePageForAMoment() {
        var side = DeskSide(kept: false)
        side.shows(true, gives: true)
        side.turns()
        #expect(!projects(side, gives: false))
    }

    /// The other lists are there also while the projects are hidden, and nothing would bring them back.
    @Test(arguments: [true, false]) func onlyTheProjectsHideAndTheOtherListsStay(kept: Bool) {
        let side = DeskSide(kept: kept)
        let lists: [PhoneTab] = (kept ? [.projects] : []) + [.inbox, .agents, .keys]
        #expect(PhoneTab.allCases.filter { side.shown(on: $0, gives: false) } == lists)
        #expect(PhoneTab.allCases.filter { side.beside(on: $0, gives: false) } == lists)
        #expect(PhoneTab.allCases.filter(DeskSide.folds) == [.projects])
    }

    @Test func aPlaceWithNothingInItHasNoListAndTheProjectsKeepTheirs() {
        let side = DeskSide()
        #expect(PhoneTab.allCases.filter { side.shown(on: $0, gives: false, full: false) } == [.projects])
        #expect(PhoneTab.allCases.filter { side.beside(on: $0, gives: false, full: false) } == [.projects])
    }
}

struct DeskSidePropertyTests {
    /// Whatever comes or goes, in any window and on any page: the list and the pane go to their places in one update, and in a
    /// narrow window neither of the two gets another width while they take turns.
    @Test func whateverComesOrGoesTheListAndThePaneGoTogether() throws {
        for cols in [DeskColumns.mac, .pad] {
            for seed in 1...UInt64(500) {
                var rng = SplitMix(seed)
                var (side, window, open, tab) = (DeskSide(), Double(744 + rng.next(756)), false, PhoneTab.projects)
                let dragged = (list: Double(180 + rng.next(240)), pane: Double(300 + rng.next(400)))
                var gives: Bool { DeskSide.folds(on: tab) && open && cols.narrow(window) }
                var places: DeskPlaces {
                    cols.places(in: window, DeskBeside(listed: side.beside(on: tab, gives: gives), paned: open, list: dragged.list, pane: dragged.pane))
                }
                var was = places
                for step in 0..<60 {
                    let at = "\(cols == .mac ? "Mac" : "iPad"), seed \(seed), step \(step), \(window) wide"
                    let gave = gives
                    let turn = rng.next(6)
                    switch turn {
                    case 0, 1: if !DeskSide.turns(on: tab) { open.toggle() }
                    case 2, 3: if DeskSide.folds(on: tab) { side.shows(!side.shown(on: tab, gives: gives), gives: gives) }
                    case 4: (tab, open) = ([PhoneTab.projects, .inbox, .agenda, .machines, .agents, .keys][Int(rng.next(6))], false)
                    default: window = Double(744 + rng.next(756))
                    }
                    let first = places
                    if gave != gives { side.turns() }
                    try #require(first == places, "\(at): the page is sent to \(first.page), then to \(places.page)")
                    try #require(!(places.ahead > 0 && places.under > 0 && cols.narrow(window)), "\(at): both stand beside the page")
                    try #require(gives || (places.ahead > 0) == side.shown(on: tab, gives: gives), "\(at): the list is \(side), the page begins at \(places.lead)")
                    if turn < 4, cols.narrow(window) {
                        try #require((places.list, places.pane) == (was.list, was.pane), "\(at): \(was.list) and \(was.pane) became \(places.list) and \(places.pane)")
                    }
                    was = places
                }
            }
        }
    }
}
