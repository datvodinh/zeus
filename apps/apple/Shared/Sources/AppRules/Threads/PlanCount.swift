/// What a thread's capsule counts, and which step of its plan is in hand (design system 69).
public enum PlanCount {
    static let inHand: Set<String> = ["now", "doing", "in_progress", "failed"]

    /// The step being worked on. A thread at rest has none: a step it left at "now" is drawn as not done, since
    /// nothing is working on it and nothing may pulse.
    public static func isNow(_ state: String, rested: Bool) -> Bool { !rested && inHand.contains(state) }

    /// "2/5": the step in hand and how many there are. At rest it is the steps that were ticked off. Before the
    /// plan's steps have loaded it is the thread's own count, and with no plan it is empty.
    public static func text(steps: [String], rested: Bool, now: Int, total: Int) -> String {
        guard !steps.isEmpty else { return total > 0 ? "\(now)/\(total)" : "" }
        let done = steps.filter { $0 == "done" }.count
        if rested { return "\(done)/\(steps.count)" }
        let at = steps.firstIndex { inHand.contains($0) }.map { $0 + 1 } ?? done
        return "\(at)/\(steps.count)"
    }
}
