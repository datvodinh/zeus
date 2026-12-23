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
        (Facts(state: "needs_you", reason: "Needs approval", latest: "Ready to push"), "Ready to push"),
        (Facts(state: "paused", reason: "Paused by you", latest: "Reading"), "Paused by you"),
        (Facts(state: "done", latest: "All 212 match", schedule: "Every day"), "Every day"),
        (Facts(state: "review_ready"), "Ready for review"),
        (Facts(state: "queued", reason: "Waits for linux-02"), "Waits for linux-02"),
        (Facts(state: "working", latest: "Ran the tests", planStep: "Check the credit notes", active: true), "Check the credit notes"),
        (Facts(state: "working", active: true), "Working")
    ])
    func itsLine(_ facts: Facts, _ line: String) {
        #expect(ThreadIs(facts).line(facts) == line)
    }
}
