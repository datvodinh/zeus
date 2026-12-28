import Foundation

public struct StepWords: Equatable, Sendable {
    public var question: String
    public var says = ""
    public var told = ""
    public var command = ""
    public var code = ""
    /// The one that wants to join, where it gave its name.
    public var machine = ""
    public var yes = "Allow"
    public var no = "Don\u{2019}t Allow"
    public var allowed = "Allowed"
    public var denied = "Not allowed"

    private static let effects = [
        "push": "Send this outside the machine?", "file_write": "Write this file?",
        "file_read": "Read outside the project?", "network": "Connect to this website?", "capability": "Run this command on the machine?",
        "cu_action": "Do this on the screen?", "secret": "Let this thread use this key?"
    ]

    public init(action: String, detail: String, why: String = "", fingerprint: String = "", from: String = "", to: String = "") {
        switch action {
        case "pair":
            machine = detail.replacing(#/ \([^)]*\)$/#, with: "")
            let name = machine.isEmpty ? "this machine" : machine
            question = fingerprint.isEmpty ? "Add \(name)?" : "Does \(name) show this code?"
            code = fingerprint
            yes = fingerprint.isEmpty ? "Add It" : "Yes, Add It"
            no = "No"
            allowed = "\(name) joined"
            denied = "Not added"
        case "peer_message":
            question = "Let \(from) write to \(to)?"
            told = detail
        case "schedule":
            let named = detail.wholeMatch(of: #/(?s)Schedule "([^"]+)", (.*)/#)
            question = named.map { "Let \($0.1) run on its own?" } ?? "Let this schedule run?"
            command = named.map { String($0.2) } ?? detail
        case "repository_change":
            question = "Keep this change to the project?"
            says = "It was made outside the app. Nothing reads it until you decide."
            command = detail
            yes = "Keep It"
            no = "Undo It"
            allowed = "Kept"
            denied = "Undone"
        default:
            question = why.isEmpty ? Self.effects[action] ?? "Allow this step?" : Fmt.nice(why)
            command = detail == why ? "" : detail
        }
    }

    /// What you decide about, for its row in the list: the code to compare, or what would run.
    public var fact: String { code.isEmpty ? Self.oneLine(command) : code }

    /// The first line that says something.
    public static func oneLine(_ text: String) -> String {
        text.split(whereSeparator: \.isNewline).lazy.map { $0.trimmingCharacters(in: .whitespaces) }.first { !$0.isEmpty } ?? ""
    }

    public static func facts(_ facts: [String]) -> String {
        let pairs = facts.map { fact -> (String, String) in
            guard let space = fact.firstIndex(of: " ") else { return (fact, "") }
            return (String(fact[..<space]), String(fact[fact.index(after: space)...]))
        }
        let long = (pairs.map(\.0.count).max() ?? 0) + 2
        return pairs.map { $0.1.isEmpty ? $0.0 : $0.0.padding(toLength: long, withPad: " ", startingAt: 0) + $0.1 }.joined(separator: "\n")
    }
}
