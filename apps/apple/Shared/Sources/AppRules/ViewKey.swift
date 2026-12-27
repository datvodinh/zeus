/// The streams a client follows.
public enum Streams {
    public static func chat(_ project: String) -> String { "chat:\(project)" }
    public static func thread(_ id: String) -> String { "\(ofThreads)\(id)" }
    public static let inbox = "inbox"
    public static let fleet = "fleet"
    /// Project rows (contract 18): project.changed whenever a row's last message, counts or flags change.
    public static let projects = "projects"
    public static func schedules(_ project: String) -> String { "schedules:\(project)" }

    static let ofThreads = "thread:"
}

/// A view that folds a whole stream and is copied out of the core. In a long chat that takes longer than a frame, so it is
/// kept until it is old.
public enum ViewKey: Hashable, Sendable {
    case chat(String), threads(String), pulls(String), thread(String), steps(String)

    public var stream: String {
        switch self {
        case .chat(let project), .threads(let project), .pulls(let project): Streams.chat(project)
        case .thread(let id), .steps(let id): Streams.thread(id)
        }
    }

    /// Whether what was built is old once these streams have changed. A thread's record comes on its project's chat too, also
    /// when nobody watches the thread. A pull request comes on the streams that name it, which for one a thread opened is
    /// only the thread's. `project` is a thread's own, once it is known.
    public func isOld(after changed: Set<String>, project: String?) -> Bool {
        if changed.contains(stream) { return true }
        return switch self {
        case .thread: project.map { changed.contains(Streams.chat($0)) } ?? true
        case .pulls: changed.contains { $0.hasPrefix(Streams.ofThreads) }
        case .chat, .threads, .steps: false
        }
    }
}
