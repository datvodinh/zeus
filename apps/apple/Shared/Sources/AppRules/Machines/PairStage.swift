public enum PairStage: Equatable, Sendable {
    case waiting, noContact, joining, approve, approved, online, failed

    public static let quietMs: Int64 = 60_000

    public static func of(state: String, failure: String, quietMs: Int64) -> Self {
        switch state {
        case "joining": .joining
        case "awaiting_approval": .approve
        case "approved": .approved
        case "online": .online
        case "failed": failure == "code_expired" ? .waiting : .failed
        default: quietMs >= Self.quietMs ? .noContact : .waiting
        }
    }

    public static func started(state: String, failure: String) -> Bool {
        !state.isEmpty && state != "waiting" && !(state == "failed" && failure == "code_expired")
    }

    public var isGoing: Bool { self == .joining || self == .approved || self == .online }
}

public struct PairFailure: Equatable, Sendable {
    public let title: String
    public let text: String

    public init(_ failure: String, machine: String) {
        let name = machine.isEmpty ? "Your machine" : machine
        let again = "Run the new command on \(machine.isEmpty ? "it" : machine)."
        switch failure {
        case "code_used":
            title = "This code was already used"
            text = "Another machine used it first. If that wasn\u{2019}t you, nothing joined: you were never asked."
        case "approval_timeout":
            title = "\(name) stopped waiting"
            text = "No answer came within 15 minutes. \(again)"
        case "stopped":
            title = "\(name) stopped waiting"
            text = "Its command stopped before you answered. \(again)"
        case "denied":
            title = "\(name) was not added"
            text = "To add it after all, run a new command on it."
        default:
            title = "It couldn\u{2019}t prove its key"
            text =
                "What it signed doesn\u{2019}t match the key it joined with, so nothing joined. "
                + "Run the new command on the machine you meant to add."
        }
    }
}
