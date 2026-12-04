import Foundation

#if canImport(ActivityKit) && os(iOS)
    import ActivityKit
#endif

/// What the widgets show, written by the app into the App Group: counts and titles only, never the session.
public struct Glance: Codable, Equatable, Sendable {
    public struct Item: Codable, Equatable, Sendable {
        public var id: String
        public var title: String
        public var detail: String
        public init(id: String, title: String, detail: String) {
            self.id = id
            self.title = title
            self.detail = detail
        }
    }

    public struct Thread: Codable, Equatable, Sendable {
        public var id: String
        public var title: String
        public var state: String
        public var line: String
        /// A JPEG next to the snapshot with the thread's last screen, when it has one.
        public var frame: String?
        public init(id: String, title: String, state: String, line: String, frame: String?) {
            self.id = id
            self.title = title
            self.state = state
            self.line = line
            self.frame = frame
        }
    }

    public var inboxCount: Int
    public var top: Item?
    public var threads: [Thread]
    public var updated: Date

    public init(inboxCount: Int = 0, top: Item? = nil, threads: [Thread] = [], updated: Date = .now) {
        self.inboxCount = inboxCount
        self.top = top
        self.threads = threads
        self.updated = updated
    }

    public static let placeholder = Self(
        inboxCount: 2, top: Item(id: "", title: "Run a command", detail: "Fix the login bug"),
        threads: [Thread(id: "", title: "Fix the login bug", state: "working", line: "Running tests", frame: nil)]
    )
}

/// The App Group folder both the app and the widgets read.
public enum GlanceStore {
    public static var group: String? { Bundle.main.object(forInfoDictionaryKey: "AppGroup") as? String }

    public static var folder: URL? {
        group.flatMap { FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: $0) }
    }

    static var file: URL? { folder?.appendingPathComponent("glance.json") }

    public static func read() -> Glance? {
        guard let f = file, let d = try? Data(contentsOf: f) else { return nil }
        return try? JSONDecoder().decode(Glance.self, from: d)
    }

    public static func write(_ g: Glance) {
        guard let f = file, let d = try? JSONEncoder().encode(g) else { return }
        try? d.write(to: f, options: .atomic)
    }

    public static func frameURL(_ name: String) -> URL? { folder?.appendingPathComponent(name) }

    public static func writeFrame(_ jpeg: Data, thread: String) -> String? {
        let name = "frame-\(thread.filter { $0.isLetter || $0.isNumber || $0 == "_" }).jpg"
        guard let u = frameURL(name) else { return nil }
        return (try? jpeg.write(to: u, options: .atomic)) != nil ? name : nil
    }

    public static func clear() {
        guard let folder, let items = try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil) else { return }
        for u in items where u.lastPathComponent == "glance.json" || u.lastPathComponent.hasPrefix("frame-") {
            try? FileManager.default.removeItem(at: u)
        }
    }
}

#if canImport(ActivityKit) && os(iOS)
    /// A followed thread (or one that needs you) on the Lock Screen and in the Dynamic Island. Nothing approves from it.
    public struct ThreadActivity: ActivityAttributes {
        public struct ContentState: Codable, Hashable, Sendable {
            public var state: String
            public var step: String
            public var done: Int
            public var total: Int
            public var line: String
            public init(state: String, step: String, done: Int, total: Int, line: String) {
                self.state = state
                self.step = step
                self.done = done
                self.total = total
                self.line = line
            }
        }

        public var thread: String
        public var title: String
        public var project: String

        public init(thread: String, title: String, project: String) {
            self.thread = thread
            self.title = title
            self.project = project
        }
    }
#endif

/// Links the widgets and Live Activities open: the app routes them.
/// They use the app's own scheme (its bundle id), from the app and from its extensions alike.
public enum GlanceLink {
    public static var scheme: String {
        let id = Bundle.main.bundleIdentifier ?? "app"
        return (id.hasSuffix(".widgets") ? String(id.dropLast(8)) : id).lowercased()
    }

    // swiftlint:disable force_unwrapping - a deep link made of the app's scheme and an id always parses
    public static var inbox: URL { URL(string: "\(scheme)://inbox")! }
    public static func approval(_ id: String) -> URL { URL(string: "\(scheme)://approval/\(id)")! }
    public static func thread(_ id: String) -> URL { URL(string: "\(scheme)://thread/\(id)")! }
    // swiftlint:enable force_unwrapping
}
