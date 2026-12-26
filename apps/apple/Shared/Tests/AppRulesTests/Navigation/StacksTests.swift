import AppRules
import Testing

struct StacksTests {
    @Test func pushAndBackActOnTheCurrentTab() {
        var s = Stacks()
        s.push(.chat("p"))
        s.push(.thread("t"))
        #expect(s[.projects] == [.chat("p"), .thread("t")])
        s.tab = .agenda
        s.push(.schedule("p", "s"))
        #expect(s[.agenda] == [.schedule("p", "s")])
        #expect(s[.projects].count == 2)
        s.back()
        s.back()
        #expect(s[.agenda].isEmpty)
        s.tab = .projects
        s.back()
        #expect(s[.projects] == [.chat("p")])
    }

    @Test func selectGoesToTheTabAndSetsItsStack() {
        var s = Stacks([.projects: [.chat("p")], .machines: [.machine("m")]])
        s.select(.machines, [.credentials])
        #expect(s.tab == .machines)
        #expect(s[.machines] == [.credentials])
        #expect(s[.projects] == [.chat("p")])
        s.select(.agenda)
        #expect(s.tab == .agenda)
        #expect(s.current.isEmpty)
    }

    @Test func returnToPopsBackToTheLastCopy() {
        var s = Stacks([.projects: [.chat("p"), .thread("a"), .chat("p"), .overview("p"), .thread("b")]])
        let found = s.returnTo(.chat("p"))
        #expect(found)
        #expect(s[.projects] == [.chat("p"), .thread("a"), .chat("p")])
        let missing = s.returnTo(.chat("q"))
        #expect(!missing)
        #expect(s[.projects] == [.chat("p"), .thread("a"), .chat("p")])
    }

    @Test func replaceTopSwapsOnlyAPageThatIsThere() {
        var s = Stacks([.projects: [.chat("p"), .newThread("p")]])
        let swapped = s.replaceTop(with: .thread("t"))
        #expect(swapped)
        #expect(s[.projects] == [.chat("p"), .thread("t")])
        s.tab = .inbox
        let none = s.replaceTop(with: .thread("t"))
        #expect(!none)
        #expect(s[.inbox].isEmpty)
    }

    @Test func aStackLeftEmptyIsTheSameAsOneNeverUsed() {
        var s = Stacks()
        s.push(.chat("p"))
        s.back()
        #expect(s == Stacks())
    }
}
