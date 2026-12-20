/// An answered question is one line (design system 71): the question in small, and under it what you said. A
/// machine a project asked to use folds to its name and system, and one of three answers (design system 72).
public enum QuestionFold {
    /// The options of every item of a machine ask, in the order the broker sends them.
    public static let allowOnce = 0
    public static let alwaysAllow = 1
    public static let dontAllow = 2

    public struct Line: Equatable, Sendable {
        public var small: String
        public var said: String
        /// The answer was a no: the line shows a cross, not a check.
        public var no: Bool

        public init(small: String, said: String, no: Bool) {
            self.small = small
            self.said = said
            self.no = no
        }
    }

    /// What an answer to a machine ask reads as once given.
    public static func machineSaid(_ choice: Int) -> String {
        ["Allowed once", "Always allowed", "Not allowed"].indices.contains(choice)
            ? ["Allowed once", "Always allowed", "Not allowed"][choice] : ""
    }

    public static func machine(name: String, system: String, choice: Int) -> Line {
        Line(small: system.isEmpty ? name : "\(name) \u{00B7} \(system)", said: machineSaid(choice), no: choice == dontAllow)
    }

    /// The small line of a question from an agent or the coordinator: its header, else its prompt. A confirmation
    /// from policy shows the command it asks about.
    public static func small(policy: Bool, detail: String, header: String, prompt: String) -> String {
        policy && !detail.isEmpty ? detail : header.isEmpty ? prompt : header
    }

    /// The labels you chose with your own words last. A confirmation from policy reads as what happened to the
    /// command it shows.
    public static func line(small: String, policy: Bool, options: [String], chosen: [Int], text: String) -> Line {
        var words = chosen.compactMap { options.indices.contains($0) ? options[$0] : nil }.filter { !$0.isEmpty }
        let confirmed = policy && chosen.count == 1
        if confirmed { words = [chosen[0] == 0 ? "Allowed" : "Not allowed"] }
        if !text.isEmpty { words.append(text) }
        return Line(small: small, said: words.joined(separator: ", "), no: confirmed && chosen[0] > 0)
    }

    /// What a question closed without an answer says: deleted by you, and where, or closed with its thread.
    public static func closed(answeredFrom: String, from: String) -> String {
        if answeredFrom.isEmpty { return "Closed" }
        if answeredFrom == from { return "Deleted" }
        return "Deleted in the \(answeredFrom == "inbox" ? "Inbox" : answeredFrom)"
    }
}

/// Whether a project may run threads on a machine (design system 72): always, for one open thread, or only after
/// it asks. The machine its coordinator runs on is always one it may use.
public enum MachineAccess: String, Sendable, CaseIterable {
    case always, once, ask

    public static func of(_ machine: String, coordinator: String, always: [String], once: [String]) -> Self {
        if machine == coordinator || always.contains(machine) { return .always }
        return once.contains(machine) ? .once : .ask
    }

    public var words: String {
        switch self {
        case .always: "Always"
        case .once: "This thread"
        case .ask: "Ask"
        }
    }

    /// What a settings save sends: the machines to always allow and the ones to take back, less what the project
    /// already has that way.
    public static func changes(_ edits: [String: Self], now: (String) -> Self) -> (allow: [String], revoke: [String]) {
        let changed = edits.filter { now($0.key) != $0.value }.sorted { $0.key < $1.key }
        return (changed.filter { $0.value == .always }.map(\.key), changed.filter { $0.value == .ask }.map(\.key))
    }

    /// Names as a person lists them: "a", "a and b", "a, b and c".
    public static func listed(_ names: [String]) -> String {
        guard names.count > 1, let last = names.last else { return names.first ?? "" }
        return "\(names.dropLast().joined(separator: ", ")) and \(last)"
    }
}
