import Foundation

/// A message as Command F and Up read it: its id, its words, and whether you wrote it.
public struct Said: Equatable, Sendable {
    public let id: String
    public let text: String
    public let mine: Bool

    public init(id: String, text: String, mine: Bool) {
        self.id = id
        self.text = text
        self.mine = mine
    }
}

/// Command F in a chat or a thread: the loaded messages that hold the words, case ignored, oldest first so the newest
/// is last. It starts on the newest, since the chat sits at the bottom; next goes down and previous up, each wrapping.
public struct Finder: Equatable, Sendable {
    public private(set) var query = ""
    public private(set) var hits: [String] = []
    private var at: Int?

    public init() {}

    public var current: String? { at.map { hits[$0] } }

    /// "3 of 12"; "No matches" for words found nowhere; nothing before you type.
    public var count: String {
        if Self.words(query).isEmpty { return "" }
        guard let at else { return "No matches" }
        return "\(at + 1) of \(hits.count)"
    }

    public static func holds(_ text: String, _ query: String) -> Bool {
        let q = words(query)
        return !q.isEmpty && text.range(of: q, options: .caseInsensitive) != nil
    }

    /// New words: the matches again, on the newest.
    public mutating func search(_ query: String, in said: [Said]) {
        self.query = query
        hits = said.filter { Self.holds($0.text, query) }.map(\.id)
        at = hits.isEmpty ? nil : hits.count - 1
    }

    /// The feed changed under the bar: the current match stays while it still holds the words, else the newest.
    public mutating func update(_ said: [Said]) {
        let was = current
        hits = said.filter { Self.holds($0.text, query) }.map(\.id)
        if let was, let i = hits.firstIndex(of: was) {
            at = i
        } else {
            at = hits.isEmpty ? nil : hits.count - 1
        }
    }

    public mutating func next() { step(1) }

    public mutating func previous() { step(-1) }

    private mutating func step(_ by: Int) {
        guard let at, !hits.isEmpty else { return }
        self.at = (at + by + hits.count) % hits.count
    }

    private static func words(_ query: String) -> String { query.trimmingCharacters(in: .whitespacesAndNewlines) }
}

/// Which column Command F opens its bar in: a chat (`.chat`) or a thread (`.thread`), or none.
public enum FindPlace {
    /// The phone: the chat or thread on top of the current tab.
    public static func phone(top: Route?) -> Route? {
        switch top {
        case .chat, .thread: top
        default: nil
        }
    }

    /// The desk: the column you last typed in while it still shows, else the chat in the main column. `pane` is the
    /// page on top of an open pane; with Inbox, Schedules or Machines in the main column there is no chat.
    public static func desk(chat: String?, pane: Route?, typedIn: Route?) -> Route? {
        guard let chat else { return nil }
        if case .thread = pane, typedIn == pane { return pane }
        return .chat(chat)
    }
}
