public enum ThreadGroup: String, Sendable, CaseIterable {
    case asks = "Needs you"
    case works = "Working"
    case done = "Done"

    public init(_ phase: ThreadIs) {
        switch phase {
        case .asks, .failed: self = .asks
        case .busy, .waits, .paused: self = .works
        case .done: self = .done
        }
    }
}
