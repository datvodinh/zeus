import AppRules
import Testing

struct RouteTests {
    @Test func aPageKnowsItsProject() {
        let of: (String) -> String? = { $0 == "t" ? "p" : nil }
        let inside: [Route] = [
            .chat("p"), .overview("p"), .project("p"), .projectMachines("p"), .runsOn("p"), .newThread("p"), .files("p", "/"), .pulls("p"),
            .links("p"), .file(FileSpot(project: "p", path: "/a.md")), .artifact("p", "a"), .schedule("p", "s"), .scheduleRun("p", "s", "r"),
            .thread("t"), .change(.work(thread: "t")), .change(.pull(project: "p", repo: "a/b", number: 1, stream: "s"))
        ]
        for r in inside { #expect(r.project(of: of) == "p", "\(r)") }
        for r in [Route.thread("gone"), .machine("m"), .inbox, .archived] { #expect(r.project(of: of) == nil, "\(r)") }
    }

    @Test func aPageOfTheMachinesTabKnowsItsPart() {
        #expect(Route.machine("m").part == .machines)
        #expect(Route.harness("codex").part == .agents)
        #expect(Route.credential("k").part == .connections)
        #expect(Route.chat("p").part == nil)
    }
}
