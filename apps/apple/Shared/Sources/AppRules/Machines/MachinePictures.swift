public struct SnapshotFacts: Equatable, Sendable {
    public let state: String
    public let reason: String
    public let stillMs: Int64

    public init(state: String, reason: String, stillMs: Int64) {
        self.state = state
        self.reason = reason
        self.stillMs = stillMs
    }
}

public enum PictureRules {
    public static func accepts(stored: Int64?, incoming: Int64) -> Bool {
        incoming > 0 && incoming > (stored ?? 0)
    }

    public static func dropCopy(_ facts: SnapshotFacts?) -> Bool {
        guard let facts else { return false }
        return facts.state == "off" || facts.stillMs == 0
    }

    public static func stale(stored: Set<String>, paired: Set<String>) -> Set<String> {
        stored.subtracting(paired)
    }
}
