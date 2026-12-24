import Foundation

public struct StepWords: Equatable, Sendable {
    public var question: String
    public var says = ""
    public var told = ""
    public var command = ""
    public var code = ""
    public var yes = "Allow"
    public var no = "Don\u{2019}t Allow"
    public var allowed = "Allowed"
    public var denied = "Not allowed"

    private static let effects = [
        "push": "Publish outside the machine?", "push_branch": "Push this branch?", "file_write": "Write this file?",
        "file_read": "Read outside the project?", "network": "Reach this address?", "capability": "Use this on the machine?",
        "cu_action": "Do this on the screen?", "secret": "Hand this connection to the thread?"
    ]

    public init(action: String, detail: String, why: String = "", fingerprint: String = "", from: String = "", to: String = "") {
        switch action {
        case "pair":
            let name = detail.replacing(#/ \([^)]*\)$/#, with: "")
            let machine = name.isEmpty ? "this machine" : name
            question = fingerprint.isEmpty ? "Add \(machine)?" : "Does \(machine) show this code?"
            code = fingerprint
            yes = fingerprint.isEmpty ? "Add It" : "Yes, Add It"
            no = "No"
            allowed = "\(machine) joined"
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
            no = "Put It Back"
            allowed = "Kept"
            denied = "Put back"
        default:
            question = why.isEmpty ? Self.effects[action] ?? "Allow this step?" : Fmt.nice(why)
            command = detail == why ? "" : detail
        }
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
