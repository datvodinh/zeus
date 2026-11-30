import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// What a thread feed needs beyond its items to draw the agent's activity.
struct ThreadLive {
    var thread: ThreadVm?
    var plan: [StepVm] = []
    var machine = ""
    var retry: () -> Void = {}
    var log: () -> Void = {}
}

/// Chat and thread feeds: one renderer for every item kind from the core.
struct FeedView: View {
    @Environment(Nav.self) private var nav
    let items: [Item]
    let stream: String
    let project: String
    var inThread = false
    var live: ThreadLive?
    /// Chat only: the coordinator is answering, since this time.
    var working = false
    var workingSince: Int64 = 0
    /// The pull requests its messages may name.
    var pulls: [PullVm] = []
    @State private var unfolded: Set<String> = []

    var body: some View {
        let deleting = MessageActions.shared.deleting
        let deleted = MessageActions.shared.deleted
        let rows = Feed.rows(items).filter { r in
            if deleted.contains(r.id) { return false }
            if case .item(let it) = r, it.marks?.deleted == true, !deleting.contains(r.id) { return false }
            return true
        }
        let layout = FeedLayout(rows: rows, inThread: inThread)
        let marks = Marks(items: items, thread: live?.thread, working: working)
        let tagged = Set(
            items.flatMap { it -> [String] in
                switch it {
                case .message(_, _, _, _, let text, _, _, _, _, _, _, _):
                    guard text.contains("(thread:") else { return [] }
                    return text.matches(of: /\(thread:([^)\s]+)\)/).map { String($0.output.1) }
                case .question(_, _, let q) where q.state == "open" && !q.thread.isEmpty:
                    return [q.thread]
                default:
                    return []
                }
            })
        let sight = FeedSight(
            inThread: inThread, compact: nav.compact, failedThread: live?.thread?.state == "failed",
            openThought: marks.openThought, turnMs: marks.turnMs, tagged: tagged, pulls: pulls)
        let entries = FeedEntry.list(rows, layout: layout, unfolded: unfolded, sight: sight)
        let lastAgent = inThread ? rows.last { if case .item(.agent) = $0 { true } else { false } }?.id : nil
        LazyVStack(alignment: .leading, spacing: 12) {
            ForEach(entries) { e in
                // One view for each entry, whatever it holds: a stack whose rows may each be none, one or two views
                // has to walk every row before it to place the ones on screen.
                VStack(alignment: .leading, spacing: 12) {
                    if let ts = e.mark { TimeMark(ts: ts) }
                    if e.notes > 0 {
                        CoordinatorNotes(count: e.notes) {
                            withAnimation(.easeOut(duration: 0.2)) { _ = unfolded.insert(e.id) }
                        }
                    } else if e.notes == 0 {
                        FeedRowView(
                            row: rows[e.index], stream: stream, project: project, inThread: inThread, marks: marks, live: live,
                            tagged: tagged, continued: layout.continued.contains(e.id))
                    }
                    if e.id == lastAgent { gitRow }
                }
                .id(e.anchor)
            }
            if lastAgent == nil { gitRow }
            if let live, let t = live.thread {
                tail(t, live: live, rows: rows, marks: marks)
            } else if working, !marks.streaming, !rows.contains(where: Marks.isRunningTools) {
                ActivityLine(since: max(workingSince, marks.lastTs ?? 0))
                    .id("activity:\(marks.lastId)")
            }
        }
        .region("feed")
        .environment(\.toolsBlocked, live?.thread?.state == "needs_you")
        .environment(\.gitPlace, GitPlace(project: project, stream: stream, pulls: pulls))
    }

    /// A thread's pull requests and how much it changes, under its last message.
    @ViewBuilder
    private var gitRow: some View {
        if inThread, let t = live?.thread { GitRow(thread: t) }
    }

    /// The newest thing that moves: Thinking (or the stalled line), or the failure block.
    @ViewBuilder
    private func tail(_ t: ThreadVm, live: ThreadLive, rows: [FeedRow], marks: Marks) -> some View {
        if t.state == "failed" {
            FailureBlock(
                ts: marks.failedAt ?? t.updatedMs, title: t.reason.isEmpty ? (marks.failure ?? "The run failed") : t.reason,
                step: live.plan.first(where: PlanCard.isNow)?.text ?? "", header: !nav.compact, retry: live.retry, log: live.log)
        } else if !nav.compact, t.inTurn, t.state != "needs_you", !marks.streaming, !rows.contains(where: Marks.isRunningTools) {
            ActivityLine(since: marks.lastTs ?? t.updatedMs, waitingOn: live.machine)
                .id("activity:\(marks.lastId)")
        }
    }
}

/// Where the feed adds a time mark, which thread posts share the connector above them, and which runs of coordinator
/// notes in a thread fold into one line (design system 28 and 46).
struct FeedLayout {
    var timeMarks: [String: Int64] = [:]
    var continued: Set<String> = []
    var foldOf: [String: String] = [:]
    var foldCount: [String: Int] = [:]

    /// Ten minutes between groups; UI tests shrink it (E2E_TIME_MARK_SECONDS) to show a time mark without waiting.
    nonisolated static var markGapMs: Int64 {
        #if DEBUG
            if let s = ProcessInfo.processInfo.environment["E2E_TIME_MARK_SECONDS"].flatMap(Int64.init) { return s * 1000 }
        #endif
        return 600_000
    }

    init(rows: [FeedRow], inThread: Bool) {
        var lastTs: Int64?
        var lastPost = ""
        var head = ""
        for r in rows {
            guard case .item(let it) = r else {
                lastPost = ""
                head = ""
                continue
            }
            var marked = false
            if !inThread {
                if let l = lastTs, it.tsMs - l > Self.markGapMs {
                    timeMarks[r.id] = it.tsMs
                    marked = true
                }
                lastTs = it.tsMs
            }
            if case .message(_, _, let author, _, _, _, _, _, _, let thread, _, _) = it, author == "thread", !thread.isEmpty {
                if !marked, lastPost == thread { continued.insert(r.id) }
                lastPost = thread
            } else {
                lastPost = ""
            }
            if inThread, case .you(_, _, _, _, let author, _, _) = it, author == "coordinator" {
                if head.isEmpty { head = r.id }
                foldOf[r.id] = head
                foldCount[head, default: 0] += 1
            } else {
                head = ""
            }
        }
    }
}

/// A run of the coordinator's notes in a thread, folded: "2 messages from the coordinator ›".
struct CoordinatorNotes: View {
    let count: Int
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            HStack(spacing: 6) {
                Text(count == 1 ? "1 message from the coordinator" : "\(count) messages from the coordinator").foregroundStyle(Theme.text2)
                Image(systemName: "chevron.right").font(.scaled(size: 13, weight: .semibold)).foregroundStyle(Theme.text3)
            }
            .font(.scaled(size: 16))
            .frame(height: 22)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityIdentifier("coordinator-notes")
    }
}

/// Per-item facts the feed derives once: how long each thought took, which message streams, which of yours waits.
struct Marks {
    var thoughtMs: [String: Int64] = [:]
    var turnMs: [String: Int64] = [:]
    var queued: Set<String> = []
    var streaming = false
    var streamingId = ""
    var openThought = ""
    var lastTs: Int64?
    var lastId = ""
    var failedAt: Int64?
    var failure: String?

    init(items: [Item], thread: ThreadVm?, working: Bool = false) {
        let inTurn = thread?.inTurn ?? working
        var turnStart: Int64?
        var midTurn = false
        for (i, it) in items.enumerated() {
            switch it {
            case .thought(let id, let ts, _):
                if i + 1 < items.count { thoughtMs[id] = max(1000, items[i + 1].tsMs - ts) } else { openThought = id }
                midTurn = true
            case .agent, .tool:
                midTurn = true
            case .you(let id, let ts, _, _, _, _, _):
                if inTurn, midTurn, i == items.count - 1 || items[(i + 1)...].allSatisfy({ if case .you = $0 { true } else { false } }) {
                    queued.insert(id)
                }
                if !midTurn, turnStart == nil { turnStart = ts }
            case .turnEnd(let id, let ts, _):
                turnMs[id] = ts - (turnStart ?? ts)
                turnStart = nil
                midTurn = false
            case .finished(_, let ts, let summary, let failed, _):
                if failed { failedAt = ts; failure = summary.isEmpty ? nil : summary }
            default:
                break
            }
            if turnStart == nil, midTurn { turnStart = it.tsMs }
        }
        if let last = items.last {
            lastTs = last.tsMs
            lastId = last.itemId
            if inTurn, case .agent(let id, _, _, _) = last { streaming = true; streamingId = id }
            if inTurn, case .message(let id, _, let author, _, _, _, _, _, _, _, _, _) = last, author == "coordinator" { streaming = true; streamingId = id }
        }
        if !inTurn { openThought = "" }
    }

    static func isRunningTools(_ r: FeedRow) -> Bool {
        if case .tools(_, let ts) = r { return ts.contains(where: \.running) }
        return false
    }
}

extension Optional where Wrapped == Bool {
    var orFalse: Bool { self ?? false }
}
