import AppRules
import ClientKit
import CoreFFI
import Mochi

struct Now: Equatable {
    var mood: Mood
    var words = ""
    var item = ""
    var live = false

    static func doing(_ work: Work, _ words: String? = nil) -> Self {
        Self(mood: work.mood, words: words ?? work.words, item: work.item, live: true)
    }

    private static let recent = 24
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

    static func chat(_ chat: ChatView, asks: Bool, offline: Bool, failed: Bool, listens: Bool) -> Self {
        if offline { return Self(mood: .offline) }
        if listens { return Self(mood: .listen) }
        if failed { return Self(mood: .error) }
        if asks { return Self(mood: .ask) }
        return chat.working ? inHand(chat.items) : Self(mood: .ready)
    }

    static func thread(_ view: ThreadView, _ t: ThreadVm, asks: Bool, beside: Bool) -> Self {
        if beside { return Self(mood: .ready, words: t.latest) }
        switch t.phase(asked: asks) {
        case .asks: return Self(mood: .ask, words: t.signIn.isEmpty ? "" : t.reason.isEmpty ? "Waits for you to sign in" : t.reason)
        case .busy: return inHand(view.items)
        case .waits: return Self(mood: .queue, words: view.runs.isEmpty ? "Waiting for a machine" : "Starting", item: "mug")
        case .paused: return Self(mood: .sleep, words: t.reason.isEmpty || t.reason == "Paused by you" ? "Paused" : t.reason)
        case .failed: return Self(mood: .error)
        case .done:
            if t.state == "review_ready" { return Self(mood: .ready, words: "Ready for review") }
            let ms = lastTurn(view.items)
            return Self(mood: .ready, words: ms > 0 ? "Done in \(Fmt.took(ms))" : "Done")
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
