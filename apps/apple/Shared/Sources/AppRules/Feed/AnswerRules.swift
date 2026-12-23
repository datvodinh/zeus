public enum AnswerRules {
    public enum Kind: Sendable { case machine, confirm, choice }

    public static let yes = 0
    public static let no = 1
    public static let allowOnce = 0
    public static let alwaysAllow = 1
    public static let dontAllow = 2

    public static func pick(_ chosen: [Int], _ option: Int, multi: Bool) -> [Int] {
        guard multi else { return [option] }
        return chosen.contains(option) ? chosen.filter { $0 != option } : chosen + [option]
    }

    public static func said(options: [String], chosen: [Int], text: String) -> String {
        let labels = chosen.compactMap { options.indices.contains($0) ? options[$0] : nil }.filter { !$0.isEmpty }
        return [labels.joined(separator: ", "), text].filter { !$0.isEmpty }.joined(separator: "\n")
    }

    public static func outcome(_ kind: Kind, items: Int, chosen: Int?) -> String {
        guard items == 1, let chosen else { return "Answered" }
        switch kind {
        case .machine:
            let said = ["Allowed once", "Always allowed", "Not allowed"]
            return said.indices.contains(chosen) ? said[chosen] : "Answered"
        case .confirm: return chosen == 0 ? "Allowed" : "Not allowed"
        case .choice: return "Answered"
        }
    }

    public static func closed(_ words: String, answeredFrom: String, from: String) -> String {
        let closed =
            answeredFrom.isEmpty
            ? "Closed" : answeredFrom == from ? "Deleted" : "Deleted in the \(answeredFrom == "inbox" ? "Inbox" : answeredFrom)"
        guard let last = words.last else { return closed }
        return ".?!".contains(last) ? "\(words) \(closed)" : "\(words), \(closed.prefix(1).lowercased())\(closed.dropFirst())"
    }
}
