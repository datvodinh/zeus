public struct PlanCount: Equatable, Sendable {
    public let at: Int
    public let of: Int

    private static let inHand: Set<String> = ["now", "doing", "in_progress", "failed"]

    public init?(steps: [String], done: Bool, now: Int, total: Int) {
        guard !done else { return nil }
        guard !steps.isEmpty else {
            guard total > 0 else { return nil }
            at = max(1, now)
            of = total
            return
        }
        let ticked = steps.count { $0 == "done" }
        at = steps.firstIndex { Self.inHand.contains($0) }.map { $0 + 1 } ?? min(ticked + 1, steps.count)
        of = steps.count
    }

    public var short: String { "\(at)/\(of)" }
    public var words: String { "Step \(at) of \(of)" }
}
