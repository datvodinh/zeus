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
        for tab in [PhoneTab.inbox, .agents, .keys] { #expect(!Desk.paneShown(tab: tab, chat: nil, open: true, pages: [.machine("m")])) }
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

    @Test func aQuickFingerFromThePanesEdgeGoesBackAndASlowOneMakesItNarrower() {
        #expect(Desk.flicks(way: 90, across: 10, seconds: 0.15))
        #expect(!Desk.flicks(way: 90, across: 10, seconds: 0.6))
        #expect(!Desk.flicks(way: 40, across: 0, seconds: 0.1))
        #expect(!Desk.flicks(way: 90, across: -120, seconds: 0.15))
        #expect(!Desk.flicks(way: -90, across: 0, seconds: 0.15))
    }
}
