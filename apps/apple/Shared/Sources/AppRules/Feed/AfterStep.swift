public enum AfterStep {
    public enum Kind: Sendable { case yours, told, work, other }

    public static func waits(_ feed: [Kind], inTurn: Bool) -> Range<Int> {
        guard inTurn, let last = feed.lastIndex(where: { $0 != .yours && $0 != .told }), feed[last] == .work else { return 0..<0 }
        return (last + 1)..<feed.count
    }
}
