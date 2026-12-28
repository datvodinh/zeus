import AppRules
import Testing

struct DeskPlacesTests {
    private func places(_ cols: DeskColumns, _ window: Double, listed: Bool = true, paned: Bool = false, list: Double? = nil, pane: Double? = nil) -> DeskPlaces {
        cols.places(in: window, DeskBeside(listed: listed, paned: paned, list: list ?? cols.list, pane: pane ?? cols.pane))
    }

    @Test func thePageStandsBetweenTheListAndThePane() {
        let mac = places(.mac, 1512, paned: true)
        #expect((mac.lead, mac.page, mac.pane) == (312, 786, 414))
        let pad = places(.pad, 1210, paned: true)
        #expect((pad.lead, pad.page, pad.pane) == (328, 488, 394))
    }

    @Test func theStripStaysWhenTheListAndThePaneGo() {
        let mac = places(.mac, 1512, listed: false)
        #expect((mac.lead, mac.page) == (52, 1460))
        let pad = places(.pad, 834, listed: false)
        #expect((pad.lead, pad.page) == (66, 768))
    }

    @Test func aListDragsBetweenItsEnds() {
        #expect(places(.mac, 1512, list: 120).list == 220)
        #expect(places(.mac, 1512, list: 300).list == 300)
        #expect(places(.mac, 1512, list: 500).list == 340)
        #expect(places(.pad, 1210, list: 120).list == 232)
        #expect(places(.pad, 1210, list: 500).list == 360)
        #expect(places(.pad, 600, list: 500).list == 232)
    }

    @Test func aPaneIsAsWideAsYouDraggedItWhereItFits() {
        #expect(places(.mac, 1512, paned: true, pane: 460).pane == 460)
        #expect(places(.mac, 1512, paned: true, pane: 120).pane == 320)
        #expect(places(.mac, 1512, paned: true, pane: 1200).pane == 800)
        #expect(places(.mac, 1512, listed: false, paned: true, pane: 1200).pane == 1060)
        #expect(places(.mac, 700, listed: false, paned: true, pane: 460).pane == 320)
    }

    @Test func aWindowWithoutRoomForAllThreeIsNarrow() {
        #expect(DeskColumns.mac.narrow(1039))
        #expect(!DeskColumns.mac.narrow(1040))
        #expect(DeskColumns.pad.narrow(1032))
        #expect(!DeskColumns.pad.narrow(1100))
    }

    /// 960 is a Mac's window, 1032 and 834 are iPads upright.
    @Test func inANarrowWindowTheListAndThePaneAreAsWideAsAlone() {
        #expect(places(.mac, 960, listed: false, paned: true, pane: 900).pane == 508)
        #expect(places(.mac, 960, pane: 900).pane == 508)
        #expect(places(.pad, 1032, list: 360).list == 360)
        #expect(places(.pad, 834, listed: false, paned: true).list == 262)
    }
}

struct DeskPlacesPropertyTests {
    /// Whatever you drag, in any window that holds them: the page and an open pane keep the least they need.
    @Test func thePageAndAnOpenPaneAlwaysHaveTheirRoom() throws {
        for cols in [DeskColumns.mac, .pad] {
            for seed in 1...UInt64(2_000) {
                var rng = SplitMix(seed)
                let window = Double(800 + rng.next(1_800))
                let paned = rng.next(2) == 0
                let listed = DeskSide(kept: rng.next(3) > 0).beside(on: .projects, gives: paned && cols.narrow(window))
                let beside = DeskBeside(listed: listed, paned: paned, list: Double(100 + rng.next(500)), pane: Double(100 + rng.next(1_500)))
                let at = cols.places(in: window, beside)
                let what = "\(cols == .mac ? "Mac" : "iPad"), \(window) wide, \(beside)"
                try #require(at.lead + at.page + at.under == window, "\(what): the columns do not fill the window")
                try #require(at.page >= min(Desk.mainMin, window - at.lead - cols.paneMin), "\(what): the page has \(at.page)")
                try #require(at.pane >= cols.paneMin && at.list >= cols.listMin && at.list <= cols.listMax, "\(what): \(at)")
            }
        }
    }
}
