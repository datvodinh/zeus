import AppRules
import Testing

struct DeskTests {
    @Test func theMacIsAlwaysTheDesk() {
        for phone in [false, true] {
            for compact in [false, true] {
                #expect(AppLayout.of(mac: true, phone: phone, compactWidth: compact) == .desk)
            }
        }
    }

    @Test func anIPhoneIsAlwaysThePhoneEvenOnItsSide() {
        #expect(AppLayout.of(mac: false, phone: true, compactWidth: true) == .phone)
        #expect(AppLayout.of(mac: false, phone: true, compactWidth: false) == .phone)
    }

    @Test func anIPadIsTheDeskOnlyInARegularWidth() {
        #expect(AppLayout.of(mac: false, phone: false, compactWidth: false) == .desk)
        #expect(AppLayout.of(mac: false, phone: false, compactWidth: true) == .phone)
    }

    @Test func theMainColumnShowsTheLastProjectElseTheFirst() {
        let ps = ["a", "b", "c"]
        #expect(Desk.chat(tab: .projects, last: "b", projects: ps) == "b")
        #expect(Desk.chat(tab: .projects, last: "gone", projects: ps) == "a")
        #expect(Desk.chat(tab: .projects, last: nil, projects: ps) == "a")
        #expect(Desk.chat(tab: .projects, last: "b", projects: []) == nil)
        #expect(Desk.chat(tab: .inbox, last: "a", projects: ps) == nil)
    }

    @Test func thePaneShowsBesideAChatAndBesideAListWithSomethingOpen() {
        #expect(Desk.paneShown(tab: .projects, chat: "a", open: true, pages: []))
        #expect(!Desk.paneShown(tab: .projects, chat: "a", open: false, pages: [.thread("t")]))
        #expect(!Desk.paneShown(tab: .projects, chat: nil, open: true, pages: []))
        #expect(Desk.paneShown(tab: .machines, chat: nil, open: true, pages: [.machine("m")]))
        #expect(!Desk.paneShown(tab: .machines, chat: nil, open: true, pages: []))
        #expect(!Desk.paneShown(tab: .agenda, chat: nil, open: false, pages: [.schedule("a", "s")]))
        #expect(!Desk.paneShown(tab: .inbox, chat: nil, open: true, pages: [.machine("m")]))
    }

    @Test func thePaneLeavesTheMainColumn400() {
        #expect(DeskColumns.pad.paneMax(room: 1088, sidebar: true) == 688)
        #expect(DeskColumns.pad.paneMax(room: 1032, sidebar: false) == 632)
        #expect(DeskColumns.pad.paneMax(room: 612, sidebar: true) == DeskColumns.pad.paneMin)
        #expect(DeskColumns.mac.paneMax(room: 1200, sidebar: true) == 800)
        #expect(DeskColumns.mac.paneMax(room: 660, sidebar: true) == 320)
    }

    @Test func withoutTheSidebarTheMacsMainColumnAlsoHoldsTheWindowsButtons() {
        #expect(DeskColumns.mac.paneMax(room: 960, sidebar: false) == 488)
        #expect(DeskColumns.mac.paneMax(room: 800, sidebar: false) == 328)
    }

    @Test func theMacsPaneIsAsWideAsYouDraggedItWhereItFits() {
        #expect(DeskColumns.mac.pane(dragged: 460, most: 800) == 460)
        #expect(DeskColumns.mac.pane(dragged: 120, most: 800) == 320)
        #expect(DeskColumns.mac.pane(dragged: 900, most: 800) == 800)
        #expect(DeskColumns.mac.pane(dragged: 460, most: 200) == 320)
    }

    @Test func nextAndPreviousProjectStopAtTheEnds() {
        let all = ["a", "b", "c"]
        #expect(Desk.neighbor(of: "a", in: all, by: 1) == "b")
        #expect(Desk.neighbor(of: "c", in: all, by: -1) == "b")
        #expect(Desk.neighbor(of: "c", in: all, by: 1) == nil)
        #expect(Desk.neighbor(of: "a", in: all, by: -1) == nil)
        #expect(Desk.neighbor(of: nil, in: all, by: 1) == "a")
        #expect(Desk.neighbor(of: nil, in: all, by: -1) == nil)
        #expect(Desk.neighbor(of: "a", in: [], by: 1) == nil)
    }

    @Test func aSidebarDragsBetweenItsEnds() {
        #expect(DeskColumns.mac.sidebar(dragged: 120) == 200)
        #expect(DeskColumns.mac.sidebar(dragged: 260) == 260)
        #expect(DeskColumns.mac.sidebar(dragged: 500) == 320)
        #expect(DeskColumns.pad.sidebar(dragged: 120) == 240)
        #expect(DeskColumns.pad.sidebar(dragged: 330) == 330)
        #expect(DeskColumns.pad.sidebar(dragged: 500) == 384)
    }

    /// 1133 is an iPad mini on its side, 1210 the 11-inch one, 834 that one upright.
    @Test func anIPadsSidebarLeavesThePageAndAnOpenPaneTheirRoom() {
        let pad = DeskColumns.pad
        #expect(pad.sidebar(dragged: 384, most: pad.sidebarMost(width: 1133, paneOpen: true)) == 373)
        #expect(pad.sidebar(dragged: 384, most: pad.sidebarMost(width: 1210, paneOpen: true)) == 384)
        #expect(pad.sidebar(dragged: 384, most: pad.sidebarMost(width: 834, paneOpen: false)) == 384)
        #expect(pad.sidebar(dragged: 384, most: pad.sidebarMost(width: 600, paneOpen: false)) == 240)
        for width in stride(from: 1100.0, through: 1400, by: 7) {
            for dragged in stride(from: 200.0, through: 420, by: 9) {
                let side = pad.sidebar(dragged: dragged, most: pad.sidebarMost(width: width, paneOpen: true))
                let pane = pad.pane(dragged: 900, most: pad.paneMax(room: width - side, sidebar: true))
                #expect(width - side - pane >= Desk.mainMin, "\(width) wide, dragged to \(dragged)")
            }
        }
    }

    @Test func aQuickFingerFromThePanesEdgeGoesBackAndASlowOneMakesItNarrower() {
        #expect(Desk.flicks(way: 90, across: 10, seconds: 0.15))
        #expect(!Desk.flicks(way: 90, across: 10, seconds: 0.6))
        #expect(!Desk.flicks(way: 40, across: 0, seconds: 0.1))
        #expect(!Desk.flicks(way: 90, across: -120, seconds: 0.15))
        #expect(!Desk.flicks(way: -90, across: 0, seconds: 0.15))
    }

    @Test func aWindowWithoutRoomForAllThreeIsNarrow() {
        #expect(DeskColumns.mac.narrow(999))
        #expect(!DeskColumns.mac.narrow(1000))
        #expect(DeskColumns.pad.narrow(1032))
        #expect(!DeskColumns.pad.narrow(1100))
    }

    /// 960 is a Mac's window, 1032 and 834 are iPads upright.
    @Test func inANarrowWindowTheSidebarAndThePaneAreAsWideAsAlone() {
        let (mac, pad) = (DeskColumns.mac, DeskColumns.pad)
        #expect(mac.paneMost(width: 960, sidebar: 240) == 488)
        #expect(mac.paneMost(width: 1200, sidebar: 240) == 560)
        #expect(mac.paneMost(width: 1200, sidebar: 0) == 728)
        #expect(pad.paneMost(width: 834, sidebar: 288) == 434)
        #expect(pad.sidebarMost(width: 1032, paneOpen: true) == 632)
        #expect(pad.sidebar(dragged: 288, most: pad.sidebarMost(width: 834, paneOpen: true)) == 288)
    }
}
