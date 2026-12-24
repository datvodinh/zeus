public enum ScreenCard: Equatable, Sendable {
    case none
    case ask(owner: String)
    case why(String, hint: String)

    public static func of(_ facts: SnapshotFacts?, os: String, online: Bool) -> Self {
        guard let facts, online else { return .none }
        switch facts.state {
        case "off": return .ask(owner: owner(os))
        case "unavailable": return reason(facts.reason, owner: owner(os))
        default: return .none
        }
    }

    public static func owner(_ os: String) -> String {
        switch os {
        case "darwin", "macos": "Mac"
        case "windows": "PC"
        default: "machine"
        }
    }

    public static func title(owner: String) -> String { "Show this \(owner)\u{2019}s screen?" }

    public static func keptLine(device: String) -> String { "Only the newest picture is kept, and only on your \(device)." }

    private static func reason(_ r: String, owner: String) -> Self {
        switch r {
        case "display": .why("No screen is attached", hint: "")
        case "wayland": .why("This machine uses Wayland, which can\u{2019}t be pictured yet", hint: "")
        case "permission":
            .why(
                "Waiting for Screen Recording on this \(owner)",
                hint: "Allow it in System Settings \u{203A} Privacy & Security \u{203A} Screen Recording.")
        case "away": .why("This \(owner) is away right now", hint: "")
        default: .why("This \(owner) can\u{2019}t be pictured yet", hint: "")
        }
    }
}
