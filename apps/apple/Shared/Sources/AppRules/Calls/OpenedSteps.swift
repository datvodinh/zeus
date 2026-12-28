/// What is open in a feed: the line of a run of steps, a group of one kind in it, and a step.
public struct OpenedSteps: Equatable, Sendable {
    public private(set) var ids: Set<String> = []
    /// What you have opened or closed yourself.
    private var asked: Set<String> = []

    public init() {}

    public mutating func sets(_ id: String, _ on: Bool) {
        asked.insert(id)
        if on { ids.insert(id) } else { ids.remove(id) }
    }

    /// Steps become a group as more of one kind come. One that is open in it stays in sight, unless you have closed the group.
    public mutating func groups(_ steps: [String], as id: String) {
        if !asked.contains(id), steps.contains(where: ids.contains) { ids.insert(id) }
    }
}
