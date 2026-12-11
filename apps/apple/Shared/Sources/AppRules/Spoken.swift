/// What VoiceOver says for a glyph drawn without a word beside it (design system, Accessibility: a status is a glyph
/// plus a word). A glyph that sits beside its word is hidden instead, so the word is said once.
public enum Spoken {
    /// A thread's chip in a message: the state its glyph draws, as `TagStyle.Kind` reads the thread's state.
    public static func threadChip(_ state: String) -> String {
        switch state {
        case "needs_you": "Needs you"
        case "done", "review_ready": "Done"
        case "failed": "Failed"
        case "working": "Working"
        default: "Starting"
        }
    }

    /// A schedule's row on the Overview: the pause glyph or the clock.
    public static func schedule(_ state: String) -> String {
        state == "paused" ? "Paused" : "Scheduled"
    }

    /// A desktop with no picture and not starting: the lock of a host whose screen is off to agents, else the power
    /// glyph of one that is off.
    public static func desktop(locked: Bool) -> String {
        locked ? "Locked" : "Off"
    }
}
