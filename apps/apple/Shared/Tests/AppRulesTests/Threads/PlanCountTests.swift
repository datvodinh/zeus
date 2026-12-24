import Testing

@testable import AppRules

@Suite("Which step of a thread's plan is in hand")
struct PlanCountTests {
    @Test(
        arguments: [
            (["done", "now", "todo"], "2/3"), (["done", "in_progress"], "2/2"), (["done", "failed", "todo"], "2/3"), (["done", "done", "todo"], "3/3"),
            (["todo", "todo"], "1/2"), (["done", "done"], "2/2")
        ])
    func steps(states: [String], count: String) {
        #expect(PlanCount(steps: states, done: false, now: 9, total: 9)?.short == count)
    }

    @Test("before its steps have loaded, the thread's own count stands in")
    func ownCount() {
        #expect(PlanCount(steps: [], done: false, now: 0, total: 5)?.words == "Step 1 of 5")
        #expect(PlanCount(steps: [], done: false, now: 0, total: 0) == nil)
    }

    @Test("a thread that is done counts nothing")
    func done() {
        #expect(PlanCount(steps: ["done", "now"], done: true, now: 2, total: 2) == nil)
    }
}
