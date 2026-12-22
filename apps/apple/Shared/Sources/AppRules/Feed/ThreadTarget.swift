/// The message a thread opens on when you tap a "From" or "Sent to" line in the chat. The chat's message and the
/// thread's own copy of it are two events, so the thread's one is found by its id first and else by the time.
public struct ThreadTarget: Equatable, Sendable {
    public enum Kind: Sendable, Equatable {
        /// What the thread sent the coordinator.
        case report
        /// What the coordinator sent the thread.
        case sent
    }

    public struct Candidate: Sendable, Equatable {
        public let id: String
        public let ts: Int64

        public init(id: String, ts: Int64) {
            self.id = id
            self.ts = ts
        }
    }

    public enum Step: Sendable, Equatable {
        /// Not yet: the thread is still loading, or it is another thread.
        case wait
        case show(String)
        /// The thread holds nothing of that kind: it stays at its end.
        case drop
    }

    public let thread: String
    public let kind: Kind
    public let message: String
    public let ts: Int64

    public init(thread: String, kind: Kind, message: String, ts: Int64) {
        self.thread = thread
        self.kind = kind
        self.message = message
        self.ts = ts
    }

    /// What the thread does with it: `candidates` are the thread's messages of this kind.
    public func step(thread: String, loaded: Bool, candidates: [Candidate]) -> Step {
        guard thread == self.thread, loaded else { return .wait }
        if candidates.contains(where: { $0.id == message }) { return .show(message) }
        let near = candidates.min { abs($0.ts - ts) < abs($1.ts - ts) }
        return near.map { .show($0.id) } ?? .drop
    }

    /// Opening a thread keeps the target only when it is that thread's.
    public func kept(opening thread: String) -> Bool { thread == self.thread }
}
