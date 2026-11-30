import ClientKit
import CoreFFI
import SwiftUI

/// One place in a feed's lazy stack. Each entry draws exactly one view, so the stack knows where every row sits
/// without walking the whole feed on each frame of a scroll, and an entry is small, so what it does walk is cheap
/// to copy (docs/performance.md).
struct FeedEntry: Identifiable {
    let id: String
    /// Where the row sits in the feed's rows.
    let index: Int
    /// The time mark above the row, when a new group starts here.
    var mark: Int64?
    /// More than zero for the head of a folded run of coordinator notes: the line that stands for the run. Below
    /// zero for a folded row that keeps only its time mark.
    var notes = 0
    /// What a jump scrolls to: a question's "q:<id>", else the row's own id.
    var anchor: String
}

/// What an entry needs to know to leave out a row that draws nothing.
struct FeedSight {
    var inThread = false
    var compact = false
    var failedThread = false
    var openThought = ""
    var turnMs: [String: Int64] = [:]
    var tagged: Set<String> = []
    var pulls: [PullVm] = []
}

extension FeedEntry {
    /// The entries of a feed: rows folded into a run's head are left out, and so is a row that draws nothing, so
    /// no entry leaves an empty gap in the stack.
    static func list(_ rows: [FeedRow], layout: FeedLayout, unfolded: Set<String>, sight: FeedSight) -> [FeedEntry] {
        var out: [FeedEntry] = []
        out.reserveCapacity(rows.count)
        for (i, r) in rows.enumerated() {
            let id = r.id
            let mark = layout.timeMarks[id]
            if let head = layout.foldOf[id], !unfolded.contains(head) {
                if head == id {
                    out.append(FeedEntry(id: id, index: i, mark: mark, notes: layout.foldCount[head] ?? 1, anchor: id))
                } else if let mark {
                    out.append(FeedEntry(id: id, index: i, mark: mark, notes: -1, anchor: id))
                }
                continue
            }
            guard mark != nil || draws(r, sight) else { continue }
            var anchor = id
            if case .item(.question(_, _, let q)) = r { anchor = "q:\(q.id)" }
            out.append(FeedEntry(id: id, index: i, mark: mark, anchor: anchor))
        }
        return out
    }

    /// False only for a row `FeedRowView` draws nothing for. Keep the two in step: a row wrongly kept leaves a gap,
    /// a row wrongly dropped is lost.
    static func draws(_ r: FeedRow, _ s: FeedSight) -> Bool {
        switch r {
        case .tools:
            return s.inThread
        case .item(let it):
            switch it {
            case .tool:
                return false
            case .thought(let id, _, _):
                return id != s.openThought
            case .thread(_, _, let t):
                return !s.inThread && !s.tagged.contains(t.id)
            case .approval(_, _, let a):
                return a.status == "pending"
            case .output(_, _, let o):
                return !(s.inThread && s.pulls.opened(o) != nil)
            case .finished(_, _, _, let failed, _):
                return !(s.inThread && failed && s.failedThread)
            case .turnEnd(let id, _, let reason):
                switch reason {
                case "", "completed", "end_turn": return s.inThread && !s.compact && (s.turnMs[id] ?? 0) > 0
                case "error": return false
                default: return true
                }
            default:
                return true
            }
        }
    }
}
