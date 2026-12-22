import AppRules
import CoreFFI

extension ThreadTarget {
    /// The thread's own messages a line of the chat can stand for: what it sent the coordinator, or what the
    /// coordinator sent it.
    func candidates(_ items: [Item]) -> [Candidate] {
        items.compactMap { it -> Candidate? in
            switch (kind, it) {
            case (.report, .relay(let id, let ts, _, _, _)): return Candidate(id: id, ts: ts)
            case (.sent, .you(let id, let ts, _, _, let author, _, _)) where author == "coordinator": return Candidate(id: id, ts: ts)
            default: return nil
            }
        }
    }
}
