import AppRules
import Testing

struct ThreadIsTests {
    typealias Facts = ThreadIs.Facts

    @Test(arguments: [
        (Facts(state: "failed", rested: true), false, ThreadIs.failed),
        (Facts(state: "needs_you"), false, .asks),
        (Facts(state: "working", active: true), true, .asks),
        (Facts(state: "working", active: true, rested: true), false, .done),
        (Facts(state: "review_ready"), false, .done),
        (Facts(state: "paused"), false, .paused),
        (Facts(state: "working", active: true), false, .busy),
        (Facts(state: "queued"), false, .waits)
    ])
    func whatAThreadIs(_ facts: Facts, _ asked: Bool, _ is: ThreadIs) {
        #expect(ThreadIs(facts, asked: asked) == `is`)
    }

    @Test(arguments: [
        (Facts(state: "failed", reason: "The disk was full"), "The disk was full"),
        (Facts(state: "failed"), "Failed"),
        (Facts(state: "needs_you", reason: "Sign in to Codex", latest: "Ready to push", signIn: true), "Sign in to Codex"),
        (Facts(state: "needs_you", reason: "Needs approval", latest: "Ask you"), "Waits for you"),
        (Facts(state: "paused", reason: "Paused by you", latest: "Reading"), "Paused by you"),
        (Facts(state: "done", latest: "All 212 match", schedule: "Every day"), "Every day"),
        (Facts(state: "done", latest: "**All 212** match, see [the notes](thread:t1)\n\n- one"), "All 212 match, see the notes one"),
        (Facts(state: "working", latest: "Ran `make`", planStep: "```", active: true), "Ran make"),
        (Facts(state: "review_ready"), "Ready for review"),
        (Facts(state: "queued", reason: "Waits for linux-02"), "Waits for linux-02"),
        (Facts(state: "working", latest: "Ran the tests", planStep: "Check the credit notes", active: true), "Check the credit notes"),
        (Facts(state: "working", active: true), "Working")
    ])
    func itsLine(_ facts: Facts, _ line: String) {
        #expect(ThreadIs(facts).line(facts) == line)
    }

    @Test(arguments: [
        (Facts(state: "needs_you", reason: "Needs approval"), "mac-studio", "", "Needs approval"),
        (Facts(state: "needs_you"), "mac-studio", "", "Needs you"),
        (Facts(state: "working", latest: "Ran the tests", active: true), "mac-studio", "Reading the receipts", "Reading the receipts"),
        (Facts(state: "working", latest: "Ran the tests", active: true), "mac-studio", "", "Ran the tests"),
        (Facts(state: "queued"), "", "", "Waiting for a machine"),
        (Facts(state: "queued", reason: "Waits for linux-02"), "linux-02", "", "Waits for linux-02"),
        (Facts(state: "paused", reason: "Paused by you"), "mac-studio", "", "Paused"),
        (Facts(state: "failed", reason: "The disk was full"), "mac-studio", "", "Failed on mac-studio"),
        (Facts(state: "failed"), "", "", "Failed"),
        (Facts(state: "review_ready"), "mac-studio", "", "Ready for review"),
        (Facts(state: "done"), "mac-studio", "", "Done")
    ])
    func whatStandsUnderItsName(_ facts: Facts, _ machine: String, _ step: String, _ says: String) {
        #expect(ThreadIs(facts).status(facts, on: machine, step: step, updatedMs: 0) == says)
    }
}
