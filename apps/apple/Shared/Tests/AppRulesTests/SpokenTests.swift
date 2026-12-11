import AppRules
import Testing

/// The words VoiceOver says for a glyph that stands without a word beside it.
struct SpokenTests {
    @Test func aThreadChipSaysItsState() {
        #expect(Spoken.threadChip("needs_you") == "Needs you")
        #expect(Spoken.threadChip("working") == "Working")
        #expect(Spoken.threadChip("done") == "Done")
        #expect(Spoken.threadChip("review_ready") == "Done")
        #expect(Spoken.threadChip("failed") == "Failed")
    }

    @Test func aThreadChipWithoutAKnownStateIsStarting() {
        // The chip draws the open ring for these, so it says the same word.
        for s in ["", "queued", "paused", "something new"] {
            #expect(Spoken.threadChip(s) == "Starting")
        }
    }

    @Test func everyStateGetsAWord() {
        let words: Set = ["Needs you", "Working", "Done", "Failed", "Starting"]
        for s in ["needs_you", "working", "done", "review_ready", "failed", "", "x", "NEEDS_YOU"] {
            #expect(words.contains(Spoken.threadChip(s)))
        }
    }

    @Test func aScheduleSaysPausedOrScheduled() {
        #expect(Spoken.schedule("paused") == "Paused")
        #expect(Spoken.schedule("active") == "Scheduled")
        #expect(Spoken.schedule("pending_approval") == "Scheduled")
    }

    @Test func aDesktopWithoutAPictureSaysLockedOrOff() {
        #expect(Spoken.desktop(locked: true) == "Locked")
        #expect(Spoken.desktop(locked: false) == "Off")
    }
}
