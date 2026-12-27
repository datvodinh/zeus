public enum ThreadIs: String, Sendable, CaseIterable {
    case asks, busy, waits, paused, failed, done

    /// `latest` and `planStep` are as they were written. What they say is worked out for a line and nothing else: a chat
    /// asks each of its threads what it is on every change.
    public struct Facts: Sendable, Equatable {
        public var state = ""
        public var reason = ""
        public var latest = ""
        public var schedule = ""
        public var planStep = ""
        public var signIn = false
        public var active = false
        public var rested = false

        public init(
            state: String = "", reason: String = "", latest: String = "", schedule: String = "", planStep: String = "", signIn: Bool = false,
            active: Bool = false, rested: Bool = false
        ) {
            self.state = state
            self.reason = reason
            self.latest = latest
            self.schedule = schedule
            self.planStep = planStep
            self.signIn = signIn
            self.active = active
            self.rested = rested
        }
    }

    public init(_ t: Facts, asked: Bool = false) {
        switch t.state {
        case "failed": self = .failed
        case _ where asked, "needs_you": self = .asks
        case _ where t.rested, "done", "review_ready": self = .done
        case "paused": self = .paused
        default: self = t.active ? .busy : .waits
        }
    }

    public func line(_ t: Facts) -> String {
        switch self {
        case .failed: Self.first(t.reason, "Failed")
        case .asks: t.signIn && !t.reason.isEmpty ? t.reason : "Waits for you"
        case .paused: Self.first(t.reason, Preview.words(t.latest), "Paused")
        case .done: Self.first(t.schedule, Preview.words(t.latest), t.state == "review_ready" ? "Ready for review" : "Done")
        case .waits: Self.first(t.reason, Preview.words(t.latest), "Starting")
        case .busy: Self.first(Preview.words(t.planStep), Preview.words(t.latest), "Working")
        }
    }

    public func status(_ t: Facts, on machine: String, step: String, updatedMs: Int64, now: Int64 = Fmt.nowMs()) -> String {
        switch self {
        case .asks: Self.first(t.reason, said)
        case .busy: Self.first(step, line(t))
        case .waits: machine.isEmpty ? "Waiting for a machine" : line(t)
        case .paused: said
        case .failed: machine.isEmpty ? said : "\(said) on \(machine)"
        case .done: t.state == "review_ready" ? "Ready for review" : Fmt.done(updatedMs, now: now)
        }
    }

    public var said: String {
        switch self {
        case .asks: "Needs you"
        case .busy: "At work"
        case .waits: "Waiting"
        case .paused: "Paused"
        case .failed: "Failed"
        case .done: "Done"
        }
    }

    private static func first(_ words: String...) -> String { words.first { !$0.isEmpty } ?? "" }
}
