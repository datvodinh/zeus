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

    @Test func theSidebarHidesOnlyWithThePaneOpenUnder1100() {
        #expect(!Desk.sidebarHidden(paneOpen: false, width: 700))
        #expect(!Desk.sidebarHidden(paneOpen: false, width: 1440))
        #expect(Desk.sidebarHidden(paneOpen: true, width: 1032))
        #expect(Desk.sidebarHidden(paneOpen: true, width: 1099.5))
        #expect(!Desk.sidebarHidden(paneOpen: true, width: 1100))
        #expect(!Desk.sidebarHidden(paneOpen: true, width: 1376))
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

    @Test func thePaneDragsBetween360AndWhatLeavesTheMainColumn400() {
        #expect(Desk.pane == 450)
        #expect(Desk.paneMax(width: 1440, sidebar: 306) == 734)
        #expect(Desk.paneMax(width: 1032, sidebar: 0) == 632)
        #expect(Desk.paneMax(width: 900, sidebar: 306) == Desk.paneMin)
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
