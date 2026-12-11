import AppRules
import Testing

/// The stacks' moves, as `Nav` made them before they moved here.
struct StacksTests {
    @Test func pushAndBackActOnTheCurrentTab() {
        var s = Stacks()
        s.push(.chat("p"))
        s.push(.thread("t"))
        #expect(s.projects == [.chat("p"), .thread("t")])
        s.tab = .inbox
        s.push(.inboxItem("i"))
        #expect(s.inbox == [.inboxItem("i")])
        #expect(s.projects.count == 2)
        s.back()
        s.back()
        #expect(s.inbox.isEmpty)
        s.tab = .projects
        s.back()
        #expect(s.projects == [.chat("p")])
    }

    @Test func selectGoesToTheTabAndSetsItsStack() {
        var s = Stacks(projects: [.chat("p")], machines: [.agents, .agent("a")])
        s.select(.machines, [.credentials])
        #expect(s.tab == .machines)
        #expect(s.machines == [.credentials])
        #expect(s.projects == [.chat("p")])
        s.select(.schedules)
        #expect(s.tab == .schedules)
        #expect(s.current.isEmpty)
    }

    @Test func returnToPopsBackToTheLastCopy() {
        var s = Stacks(projects: [.chat("p"), .thread("a"), .chat("p"), .overview("p"), .thread("b")])
        let found = s.returnTo(.chat("p"))
        #expect(found)
        #expect(s.projects == [.chat("p"), .thread("a"), .chat("p")])
        let missing = s.returnTo(.chat("q"))
        #expect(!missing)
        #expect(s.projects == [.chat("p"), .thread("a"), .chat("p")])
    }

    @Test func replaceTopSwapsOnlyAPageThatIsThere() {
        var s = Stacks(projects: [.chat("p"), .newThread("p")])
        let swapped = s.replaceTop(with: .thread("t"))
        #expect(swapped)
        #expect(s.projects == [.chat("p"), .thread("t")])
        s.tab = .inbox
        let none = s.replaceTop(with: .thread("t"))
        #expect(!none)
        #expect(s.inbox.isEmpty)
    }

    @Test func eachTabKeepsItsOwnStack() {
        var s = Stacks()
        for (i, t) in PhoneTab.allCases.enumerated() {
            s[t] = [.machine("\(i)")]
        }
        for (i, t) in PhoneTab.allCases.enumerated() {
            s.tab = t
            #expect(s.current == [.machine("\(i)")])
        }
    }

    @Test func barHiddenUnderAPagePushedOverAScreenOwner() {
        var s = Stacks()
        #expect(!s.barHidden(.projects))
        s.push(.overview("p"))
        #expect(s.barHidden(.projects))
        s.push(.files("p", "/"))
        #expect(s.barHidden(.projects))
        #expect(!s.barHidden(.inbox))
        s.back()
        s.back()
        #expect(!s.barHidden(.projects))
    }
}
