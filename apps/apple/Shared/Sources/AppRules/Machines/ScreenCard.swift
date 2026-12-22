import Foundation

/// The card on a machine's page about pictures of its own screen: the offer while they are off, or the plain reason
/// they cannot be taken.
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

    /// "Mac", "PC" or "computer", as the machine's system writes itself.
    public static func owner(_ os: String) -> String {
        switch os {
        case "darwin", "macos": "Mac"
        case "windows": "PC"
        default: "computer"
        }
    }

    public static func title(owner: String) -> String { "Show this \(owner)'s screen?" }

    public static func keptLine(device: String) -> String { "Only the newest picture is kept, and only on your \(device)." }

    private static func reason(_ r: String, owner: String) -> Self {
        switch r {
        case "display": .why("No screen is attached", hint: "")
        case "wayland": .why("This computer uses Wayland, which can't be pictured yet", hint: "")
        case "permission":
            .why(
                "Waiting for Screen Recording on this \(owner)",
                hint: "Allow it in System Settings \u{203A} Privacy & Security \u{203A} Screen Recording.")
        case "away": .why("This computer is away right now", hint: "")
        default: .why("This computer can't be pictured yet", hint: "")
        }
    }
}
