import AppRules
import Testing

/// The count in a thread's capsule and the step its plan shows as in hand (design system 69).
struct PlanCountTests {
    @Test func itCountsTheStepInHand() {
        #expect(PlanCount.text(steps: ["done", "now", "todo", "todo"], rested: false, now: 0, total: 0) == "2/4")
        #expect(PlanCount.text(steps: ["todo", "todo"], rested: false, now: 0, total: 0) == "0/2")
        #expect(PlanCount.text(steps: ["done", "done"], rested: false, now: 0, total: 0) == "2/2")
    }

    @Test func atRestItCountsWhatWasTickedOff() {
        #expect(PlanCount.text(steps: ["now", "todo", "todo", "todo"], rested: true, now: 1, total: 4) == "0/4")
        #expect(PlanCount.text(steps: ["done", "done", "now"], rested: true, now: 3, total: 3) == "2/3")
        #expect(PlanCount.text(steps: ["done", "done"], rested: true, now: 2, total: 2) == "2/2")
    }

    @Test func beforeTheStepsLoadItIsTheThreadsOwnCount() {
        #expect(PlanCount.text(steps: [], rested: false, now: 2, total: 5) == "2/5")
        #expect(PlanCount.text(steps: [], rested: false, now: 0, total: 0).isEmpty)
    }

    @Test func nothingIsInHandOnceTheThreadIsAtRest() {
        #expect(PlanCount.isNow("now", rested: false))
        #expect(PlanCount.isNow("in_progress", rested: false))
        #expect(!PlanCount.isNow("now", rested: true))
        #expect(!PlanCount.isNow("done", rested: false))
        #expect(!PlanCount.isNow("todo", rested: false))
    }
}
