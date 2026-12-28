public enum MachineAccess: String, Sendable, CaseIterable {
    case always, once, ask

    public static func of(_ machine: String, coordinator: String, always: [String], once: [String]) -> Self {
        if machine == coordinator || always.contains(machine) { return .always }
        return once.contains(machine) ? .once : .ask
    }

    public var words: String {
        switch self {
        case .always: "Allowed"
        case .once: "This thread"
        case .ask: "Ask me first"
        }
    }

    public static func changes(_ edits: [String: Self], now: (String) -> Self) -> (allow: [String], revoke: [String]) {
        let changed = edits.filter { now($0.key) != $0.value }.sorted { $0.key < $1.key }
        return (changed.filter { $0.value == .always }.map(\.key), changed.filter { $0.value == .ask }.map(\.key))
    }
}
