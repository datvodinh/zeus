import AppRules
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
    /// The rows of the messages sent on that its "Sent to" row holds (`SentTo`), drawn under it.
    var sent: [Int] = []
    /// It is a message sent on that stands for its turn's "Sent to" row, which takes its place.
    var alone = false
    /// The thread reports that its answer holds as "From" lines (`ReportFold`), drawn under it.
    var froms: [Int] = []
    /// What the chat draws of a thread's report on this row.
    var report = Report.none
}

/// A thread's report in the project chat on the iPhone and iPad: its words live in the thread.
enum Report {
    case none
    /// Its line sits under the coordinator's answer: only what the report made is drawn here.
    case folded
    /// No answer followed it: its own line, where it arrived.
    case lone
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
    /// The entries of a feed: a row that draws nothing is left out, so no entry leaves an empty gap in the stack, and
    /// so is a message sent on that joined its turn's "Sent to" row.
    static func list(
        _ rows: [FeedRow], layout: FeedLayout, sight: FeedSight, sent: [Int: [Int]] = [:], reports: ReportFold.Plan? = nil
    ) -> [FeedEntry] {
        let joined = Set(sent.values.joined())
        var out: [FeedEntry] = []
        out.reserveCapacity(rows.count)
        for (i, r) in rows.enumerated() {
            let id = r.id
            let mark = layout.timeMarks[id]
            let carried = sent[i] ?? []
            if joined.contains(i), carried.isEmpty { continue }
            var report = Report.none
            if let reports, case .report = reportKind(r) {
                report = reports.folded.contains(i) ? .folded : .lone
                if report == .folded, !makes(r), mark == nil { continue }
            }
            guard mark != nil || draws(r, sight) else { continue }
            var anchor = id
            if case .item(.question(_, _, let q)) = r { anchor = "q:\(q.id)" }
            out.append(
                FeedEntry(
                    id: id, index: i, mark: mark, anchor: anchor, sent: carried, alone: carried.first == i,
                    froms: reports?.under[i] ?? [], report: report))
        }
        return out
    }

    /// What each row is to the chat's "Sent to" rows: your message and a turn's end start a turn, the coordinator's
    /// words are an answer.
    static func sentKind(_ r: FeedRow) -> SentTo.Kind {
        guard case .item(let it) = r else { return .other }
        switch it {
        case .message(_, _, let author, _, let text, _, _, _, _, _, _, _, _):
            if author == "human" { return .edge }
            return author == "coordinator" && !text.isEmpty ? .answer : .other
        case .turnEnd: return .edge
        case .relay: return .relay
        default: return .other
        }
    }

    /// What each row is to the chat's folding of thread reports: the coordinator's words are an answer, a thread's
    /// post is a report, and your message ends what the next answer can hold.
    static func reportKind(_ r: FeedRow) -> ReportFold.Kind {
        guard case .item(.message(_, _, let author, _, let text, _, _, _, _, _, let thread, _, _)) = r else { return .other }
        if author == "human" { return .person }
        if author == "thread", !thread.isEmpty { return .report(thread: thread) }
        return author == "coordinator" && !text.isEmpty ? .answer : .other
    }

    /// A message made something besides its words: an output, a file or an artifact, which show where it arrived.
    static func makes(_ r: FeedRow) -> Bool {
        guard case .item(.message(_, _, _, _, _, _, _, let outputs, let files, let artifacts, _, _, _)) = r else { return false }
        return !outputs.isEmpty || !files.isEmpty || !artifacts.isEmpty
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
