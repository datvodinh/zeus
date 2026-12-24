import Foundation

public struct Glance: Codable, Equatable, Sendable {
    public struct Item: Codable, Equatable, Sendable {
        public var id: String
        public var words: String
        public var project: String
        public var look: String

        public init(id: String, words: String, project: String, look: String) {
            self.id = id
            self.words = words
            self.project = project
            self.look = look
        }
    }

    public struct Thread: Codable, Equatable, Sendable {
        public var id: String
        public var name: String
        public var line: String
        public var steps = ""
        public var look: String
        public var mood: String
        public var frame: String?

        public init(id: String, name: String, line: String, look: String, mood: String) {
            self.id = id
            self.name = name
            self.line = line
            self.look = look
            self.mood = mood
        }
    }

    public var waiting = 0
    public var top: Item?
    public var threads: [Thread] = []
    public var updated = Date()

    public init() {}

    public static let placeholder: Self = {
        var g = Self()
        g.waiting = 1
        g.top = Item(id: "", words: "Push the fix to main?", project: "Billing web", look: "flower.rose")
        g.threads = [
            Thread(id: "1", name: "Fix Safari checkout", line: "Waits for you", look: "flower.rose", mood: "ask"),
            Thread(id: "2", name: "Prepare refunds", line: "Checking the October credit notes", look: "flower.rose", mood: "search"),
            Thread(id: "3", name: "Order totals", line: "Reading last night\u{2019}s numbers", look: "headphones.grape", mood: "read")
        ]
        g.threads[1].steps = "2 of 5"
        return g
    }()
}
