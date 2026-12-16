import ClientKit
import CoreFFI
import SwiftUI

/// One place in a feed's lazy stack. Each entry draws exactly one view, so the stack knows where every row sits
/// without walking the whole feed on each frame of a scroll, and an entry is small, so what it does walk is cheap
/// to copy (docs/engineering/performance.md).
struct FeedEntry: Identifiable {
    let id: String
    /// Where the row sits in the feed's rows.
    let index: Int
    /// The time mark above the row, when a new group starts here.
    var mark: Int64?
    /// What a jump scrolls to: a question's "q:<id>", else the row's own id.
    var anchor: String
}

/// What an entry needs to know to leave out a row that draws nothing.
struct FeedSight {
    var inThread = false
    var inTurn = false
    var failedThread = false
    var openThought = ""
    var tagged: Set<String> = []
    var pulls: [PullVm] = []
}

extension FeedEntry {
    /// The entries of a feed: a row that draws nothing is left out, so no entry leaves an empty gap in the stack.
    static func list(_ rows: [FeedRow], layout: FeedLayout, sight: FeedSight) -> [FeedEntry] {
        var out: [FeedEntry] = []
        out.reserveCapacity(rows.count)
        for (i, r) in rows.enumerated() {
            let id = r.id
            let mark = layout.timeMarks[id]
            guard mark != nil || draws(r, sight) else { continue }
            var anchor = id
            if case .item(.question(_, _, let q)) = r { anchor = "q:\(q.id)" }
            out.append(FeedEntry(id: id, index: i, mark: mark, anchor: anchor))
        }
        return out
    }

    /// The thread lines right under the coordinator's message that started them, or under another such line: each
    /// hangs from the bubble above instead of standing alone.
    static func hung(_ entries: [FeedEntry], rows: [FeedRow]) -> Set<String> {
        var out: Set<String> = []
        for (i, e) in entries.enumerated().dropFirst() where e.mark == nil {
            guard case .item(.thread) = rows[e.index] else { continue }
            let above = entries[i - 1]
            if out.contains(above.id) {
                out.insert(e.id)
            } else if case .item(.message(_, _, let author, _, _, _, _, _, _, _, _, _, _)) = rows[above.index], author == "coordinator" {
                out.insert(e.id)
            }
        }
        return out
    }

    /// False only for a row `FeedRowView` draws nothing for. Keep the two in step: a row wrongly kept leaves a gap,
    /// a row wrongly dropped is lost.
    static func draws(_ r: FeedRow, _ s: FeedSight) -> Bool {
        switch r {
        case .calls(_, let entries):
            // A group with nothing to say yet (a thought still open) draws no line.
            return s.inThread && CallWords.line(entries.map(\.words), inTurn: s.inTurn, blocked: false) != nil
        case .item(let it):
            switch it {
            case .tool:
                return false
            case .thought(let id, _, _):
                return id != s.openThought
            case .thread(_, _, let t):
                return !s.inThread && !s.tagged.contains(t.id)
            case .started, .artifact:
                return s.inThread
            case .approval(_, _, let a):
                return a.status == "pending"
            case .output(_, _, let o):
                return !(s.inThread && s.pulls.opened(o) != nil)
            case .finished(_, _, _, let failed, _):
                return !(s.inThread && failed && s.failedThread)
            case .turnEnd(_, _, let reason):
                switch reason {
                case "", "completed", "end_turn", "error": return false
                default: return true
                }
            default:
                return true
            }
        }
    }
}
