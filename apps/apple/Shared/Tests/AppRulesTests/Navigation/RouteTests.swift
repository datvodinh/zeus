import AppRules
import Testing

struct RouteTests {
    @Test func aPageKnowsItsProject() {
        let of: (String) -> String? = { $0 == "t" ? "p" : nil }
        let inside: [Route] = [
            .chat("p"), .overview("p"), .project("p"), .projectMachines("p"), .newThread("p"), .files("p", "/"),
            .file(FileSpot(project: "p", path: "/a.md")), .artifact("p", "a"), .schedule("p", "s"), .scheduleRun("p", "s", "r"), .thread("t"),
            .change(.work(thread: "t")), .change(.pull(project: "p", repo: "a/b", number: 1, stream: "s"))
        ]
        for r in inside { #expect(r.project(of: of) == "p", "\(r)") }
        for r in [Route.thread("gone"), .machine("m"), .inbox, .archived] { #expect(r.project(of: of) == nil, "\(r)") }
    }

    @Test func aMachineAnAgentAndAKeyKnowTheirPlaceOnTheDesk() {
        #expect(Route.machine("m").place == .machines)
        #expect(Route.harness("codex").place == .agents)
        #expect(Route.credential("k").place == .keys)
        #expect(Route.chat("p").place == nil)
    }
}
