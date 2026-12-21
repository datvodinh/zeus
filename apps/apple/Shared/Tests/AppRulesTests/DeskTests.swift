import AppRules
import Testing

/// Which layout a window draws, what the desk's columns show, and the Go menu.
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
    }

    @Test func noChatWhileInboxSchedulesOrMachinesIsOpen() {
        for t in [PhoneTab.inbox, .schedules, .machines] {
            #expect(Desk.chat(tab: t, last: "a", projects: ["a"]) == nil)
        }
    }

    @Test func thePaneShowsOnlyBesideAChat() {
        #expect(Desk.paneShown(chat: "a", open: true))
        #expect(!Desk.paneShown(chat: "a", open: false))
        #expect(!Desk.paneShown(chat: nil, open: true))
    }

    @Test func theIPadsPaneDragsBetween360AndWhatLeavesTheMainColumn400() {
        let pad = DeskColumns.of(mac: false)
        #expect(pad.pane == 450)
        #expect(pad.paneMax(width: 1440, sidebar: 306) == 734)
        #expect(pad.paneMax(width: 1032, sidebar: 0) == 632)
        #expect(pad.paneMax(width: 900, sidebar: 306) == pad.paneMin)
        #expect(pad.sidebar(dragged: 240) == 306)
    }

    @Test func theMacsColumnsAreAPointers() {
        let mac = DeskColumns.of(mac: true)
        #expect(mac.sidebar == 240)
        #expect(mac.pane == 400)
        #expect(mac.paneMax(width: 1440, sidebar: 240) == 800)
        #expect(mac.paneMax(width: 900, sidebar: 240) == 320)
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

    @Test func theMacsSidebarDragsBetween200And320() {
        let mac = DeskColumns.mac
        #expect(mac.sidebar(dragged: 120) == 200)
        #expect(mac.sidebar(dragged: 260) == 260)
        #expect(mac.sidebar(dragged: 500) == 320)
    }

    @Test func aNarrowWindowWithThePaneOpenHidesTheSidebar() {
        #expect(DeskColumns.mac.sidebarHidden(paneOpen: true, width: 999))
        #expect(!DeskColumns.mac.sidebarHidden(paneOpen: true, width: 1000))
        #expect(!DeskColumns.mac.sidebarHidden(paneOpen: false, width: 800))
        #expect(!DeskColumns.pad.sidebarHidden(paneOpen: false, width: 700))
        #expect(DeskColumns.pad.sidebarHidden(paneOpen: true, width: 1032))
        #expect(DeskColumns.pad.sidebarHidden(paneOpen: true, width: 1099))
        #expect(!DeskColumns.pad.sidebarHidden(paneOpen: true, width: 1100))
    }

    @Test func goIsChatThenTheOverviewsThreeTabs() {
        #expect(GoPage.allCases.map(\.rawValue) == ["Chat", "Threads", "Files", "Schedules"])
        #expect(GoPage.allCases.map(\.key) == ["1", "2", "3", "4"])
        #expect(GoPage.chat.overview == nil)
        #expect(GoPage.threads.overview == .threads)
        #expect(GoPage.files.overview == .files)
        #expect(GoPage.schedules.overview == .schedules)
    }
}
