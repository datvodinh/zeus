import AppRules
import Testing

/// The color of a thread's icon and the words at the end of its pill (design system 68).
struct ThreadLookTests {
    @Test func theIconFollowsTheState() {
        #expect(ThreadLook(state: "working") == .working)
        #expect(ThreadLook(state: "needs_you") == .needs)
        #expect(ThreadLook(state: "done") == .done)
        #expect(ThreadLook(state: "review_ready") == .done)
        #expect(ThreadLook(state: "failed") == .failed)
        #expect(ThreadLook(state: "paused") == .idle)
    }

    @Test func aThreadAtRestIsDoneUnlessItFailedOrWaits() {
        #expect(ThreadLook(state: "working", rested: true) == .done)
        #expect(ThreadLook(state: "failed", rested: true) == .failed)
        #expect(ThreadLook(state: "needs_you", rested: true) == .needs)
    }

    @Test func aThreadThisPlaceDoesNotKnowIsIdleAndOneNotYetWorkingIsWorking() {
        #expect(ThreadLook(state: "") == .idle)
        #expect(ThreadLook(state: "queued") == .working)
        #expect(ThreadLook(state: "something new") == .working)
    }

    @Test func everyLookHasAWord() {
        #expect(Set(ThreadLook.allCases.map(\.word)).count == ThreadLook.allCases.count)
    }

    @Test func thePillSaysTheStepWhileAPlanRuns() {
        let words = { (state: String, rested: Bool, now: Int, total: Int) in
            ThreadLook.pill(state: state, rested: rested, planNow: now, planTotal: total, done: "Done · 12:10")
        }
        #expect(words("working", false, 2, 5) == "Step 2 of 5")
        #expect(words("working", false, 0, 5) == "Working")
        #expect(words("working", false, 0, 0) == "Working")
        #expect(words("working", true, 2, 5) == "Done · 12:10")
        #expect(words("review_ready", false, 0, 0) == "Done · 12:10")
        #expect(words("needs_you", false, 2, 5) == "Needs you")
        #expect(words("failed", false, 2, 5) == "Failed")
        #expect(words("paused", false, 2, 5) == "Paused")
        #expect(words("queued", false, 0, 0) == "Starting")
    }

    @Test func aNameIsCutToTheLettersThatFit() {
        #expect(ThreadLook.cut("Fix currency", letters: 28) == "Fix currency")
        #expect(ThreadLook.cut("Add check.txt and check.bin to the repo", letters: 20) == "Add check.txt and c\u{2026}")
        #expect(ThreadLook.cut("Add check.txt and check.bin to the repo", letters: 20).count == 20)
    }

    @Test func aWiderColumnFitsMoreLetters() {
        #expect(ThreadLook.letters(width: 0, size: 17) == 28)
        #expect(ThreadLook.letters(width: 370, size: 17) == 28)
        #expect(ThreadLook.letters(width: 700, size: 15) > 60)
        #expect(ThreadLook.letters(width: 120, size: 17) == 12)
    }
}
