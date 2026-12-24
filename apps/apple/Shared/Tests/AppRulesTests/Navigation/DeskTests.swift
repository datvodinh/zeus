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
        #expect(DeskColumns.pad.paneMax(width: 1376, sidebar: 288) == 688)
        #expect(DeskColumns.pad.paneMax(width: 1032, sidebar: 0) == 632)
        #expect(DeskColumns.pad.paneMax(width: 900, sidebar: 288) == DeskColumns.pad.paneMin)
        #expect(DeskColumns.mac.paneMax(width: 1440, sidebar: 240) == 800)
        #expect(DeskColumns.mac.paneMax(width: 900, sidebar: 240) == 320)
    }

    @Test func withoutTheSidebarTheMacsMainColumnAlsoHoldsTheWindowsButtons() {
        #expect(DeskColumns.mac.paneMax(width: 960, sidebar: 0) == 488)
        #expect(DeskColumns.mac.paneMax(width: 800, sidebar: 0) == 328)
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

    @Test func onlyTheMacsSidebarDrags() {
        #expect(DeskColumns.mac.sidebar(dragged: 120) == 200)
        #expect(DeskColumns.mac.sidebar(dragged: 260) == 260)
        #expect(DeskColumns.mac.sidebar(dragged: 500) == 320)
        #expect(DeskColumns.pad.sidebar(dragged: 240) == 288)
    }

    @Test func aNarrowWindowWithThePaneOpenHidesTheSidebar() {
        #expect(DeskColumns.mac.sidebarHidden(paneOpen: true, width: 999))
        #expect(!DeskColumns.mac.sidebarHidden(paneOpen: true, width: 1000))
        #expect(!DeskColumns.mac.sidebarHidden(paneOpen: false, width: 800))
        #expect(!DeskColumns.pad.sidebarHidden(paneOpen: false, width: 700))
        #expect(DeskColumns.pad.sidebarHidden(paneOpen: true, width: 1032))
        #expect(!DeskColumns.pad.sidebarHidden(paneOpen: true, width: 1100))
    }
}
