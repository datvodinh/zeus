/// What a thread's icon says wherever the thread is named (design system 68): the color of its disc. The word that
/// goes with it is `word`, and `pill` is the longer wording at the far end of a thread's pill in the chat.
public enum ThreadLook: Sendable, Equatable, CaseIterable {
    case working, needs, done, failed, idle

    /// `state` is the thread's state on the wire, `rested` whether its turn ended with nothing waiting on anyone.
    /// A thread this place does not know (no state) is idle, and so is a paused one. One not yet working is working.
    public init(state: String, rested: Bool = false) {
        switch state {
        case "failed": self = .failed
        case "needs_you": self = .needs
        case "done", "review_ready": self = .done
        case "paused", "": self = rested ? .done : .idle
        default: self = rested ? .done : .working
        }
    }

    /// The state in a word, for VoiceOver and wherever the icon stands alone.
    public var word: String {
        switch self {
        case .working: "Working"
        case .needs: "Needs you"
        case .done: "Done"
        case .failed: "Failed"
        case .idle: "Paused"
        }
    }

    /// A thread's state at the far end of its pill: "Step 2 of 5" while it works through a plan, "Starting" before
    /// its first turn, and `done` (the app's "Done · 12:10") once it is at rest.
    public static func pill(state: String, rested: Bool, planNow: Int, planTotal: Int, done: String) -> String {
        switch ThreadLook(state: state, rested: rested) {
        case .failed: return "Failed"
        case .needs: return "Needs you"
        case .done: return done
        case .idle: return "Paused"
        case .working:
            guard state == "working" else { return "Starting" }
            return planTotal > 0 && planNow > 0 ? "Step \(planNow) of \(planTotal)" : "Working"
        }
    }

    /// How many letters of a thread's name fit in a pill on one line of a feed this wide, at this text size: the
    /// feed less the bubble's sides and the pill's own icon and ends (80), at 0.6 of the size a letter. A pill never
    /// breaks across lines, so a longer name is cut at its end. 28 before the feed is measured.
    public static func letters(width: Double, size: Double) -> Int {
        guard width > 0, size > 0 else { return 28 }
        return max(12, Int((width - 80) / (size * 0.6)))
    }

    /// A name cut to `letters`, with the three dots.
    public static func cut(_ name: String, letters: Int) -> String {
        guard name.count > letters, letters > 1 else { return name }
        return "\(name.prefix(letters - 1))\u{2026}"
    }
}
