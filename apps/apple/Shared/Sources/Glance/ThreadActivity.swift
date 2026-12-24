import Foundation

public struct GlanceAsk: Codable, Hashable, Sendable {
    public var id: String
    public var words: String
    public var command: String
    public var at: String
    public var no = ""
    public var yes = ""
    public var isQuestion: Bool

    public init(id: String, words: String, command: String, at: String, isQuestion: Bool) {
        self.id = id
        self.words = words
        self.command = command
        self.at = at
        self.isQuestion = isQuestion
    }
}

@MainActor
public enum GlanceAnswer {
    public static var give: (@MainActor @Sendable (_ id: String, _ isQuestion: Bool, _ allows: Bool) async -> Void)?
}

#if canImport(ActivityKit) && os(iOS)
    import ActivityKit

    public struct ThreadActivity: ActivityAttributes {
        public struct ContentState: Codable, Hashable, Sendable {
            public var line: String
            public var mood: String
            public var done: Int
            public var total: Int
            public var failed = false
            public var ask: GlanceAsk?

            public init(line: String, mood: String, done: Int, total: Int) {
                self.line = line
                self.mood = mood
                self.done = done
                self.total = total
            }
        }

        public var thread: String
        public var name: String
        public var project: String
        public var look: String

        public init(thread: String, name: String, project: String, look: String) {
            self.thread = thread
            self.name = name
            self.project = project
            self.look = look
        }
    }
#endif
