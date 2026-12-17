import AppRules
import Testing

/// The words VoiceOver says for a glyph that stands without a word beside it.
struct SpokenTests {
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
