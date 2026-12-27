import AppRules
import ClientKit
import CoreFFI
import Mochi

struct Now: Equatable {
    var mood: Mood?
    var words = ""
    var item = ""
    var lingers = 0.0

    var works: Bool { mood != nil }
    var isEmpty: Bool { words.isEmpty }

    static func doing(_ work: Work, _ words: String? = nil) -> Self {
        Self(mood: work.mood, words: words ?? work.words, item: work.item)
    }

    private static let recent = 24
    private static let long: Int64 = 60_000
    private static let kinds: [String: Work] = [
        "execute": .run, "read": .read, "edit": .write, "search": .search, "fetch": .search, "computer": .screen, "mcp": .tool
    ]

    static func inHand(_ items: [Item]) -> Self {
        switch items.last {
        case .relay(_, _, let thread, let title, _): return doing(.send, "To \(thread.isEmpty ? "the coordinator" : title.isEmpty ? "the thread" : title)")
        case .agent, .message(_, _, "coordinator", _, _, _, _, _, _, _, _, _, _): return doing(.write)
        default: break
        }
        let running = items.suffix(recent).reversed().lazy.compactMap(\.call).first { $0.running && !Housekeeping.hides($0.native, failed: false) }
        guard let call = running?.fact else { return doing(.think) }
        let words = CallWords.title(call, now: true)
        return doing(kinds[call.kind] ?? Work(words: words), words)
    }

    static func chat(_ chat: ChatView, sends: Bool, listens: Bool, ms: Int64) -> Self {
        guard chat.working || sends else { return Self(lingers: chat.items.last?.isYours == true ? 4 : 0.7) }
        var now = chat.working ? inHand(chat.items) : doing(.think)
        if chat.working, ms >= long { now.words += ", \(Fmt.took(ms))" }
        if listens { (now.mood, now.item) = (.listen, "") }
        return now
    }

    static func thread(_ view: ThreadView, _ t: ThreadVm, asks: Bool, beside: Bool) -> Self {
        if beside { return Self(words: t.latest) }
        switch t.phase(asked: asks) {
        case .asks: return Self(words: t.signIn.isEmpty ? "" : t.reason.isEmpty ? "Waits for you to sign in" : t.reason)
        case .busy: return inHand(view.items)
        case .waits: return Self(words: view.runs.isEmpty ? "Waiting for a machine" : "Starting")
        case .paused: return Self(words: t.reason.isEmpty || t.reason == "Paused by you" ? "Paused" : t.reason)
        case .failed: return Self()
        case .done:
            if t.state == "review_ready" { return Self(words: "Ready for review") }
            let ms = lastTurn(view.items)
            return Self(words: ms > 0 ? "Done in \(Fmt.took(ms))" : "Done")
        }
    }

    private static func lastTurn(_ items: [Item]) -> Int64 {
        guard let end = items.lastIndex(where: { if case .turnEnd = $0 { true } else { false } }) else { return 0 }
        let start = items[..<end].last {
            switch $0 {
            case .you, .started: true
            default: false
            }
        }
        return start.map { items[end].tsMs - $0.tsMs } ?? 0
    }
}

extension Item {
    var isYours: Bool {
        if case .message(_, _, let author, _, _, _, _, _, _, _, _, _, _) = self { author == "human" } else { false }
    }
}
