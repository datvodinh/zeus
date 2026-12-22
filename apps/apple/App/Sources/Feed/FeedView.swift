import AppRules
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
    /// The column's width, to the nearest ten: a thread's pill in a sentence cuts a name that would not fit a line.
    @State private var width = CGFloat.zero

    var body: some View {
        let deleting = MessageActions.shared.deleting
        let deleted = MessageActions.shared.deleted
        let rows = Feed.rows(items, inThread: inThread).filter { r in
            if deleted.contains(r.id) { return false }
            if case .item(let it) = r, it.marks?.deleted == true, !deleting.contains(r.id) { return false }
            return true
        }
        let layout = FeedLayout(rows: rows, inThread: inThread)
        let marks = Marks(items: items, thread: live?.thread, working: working)
        let tagged = Set(
            items.flatMap { it -> [String] in
                switch it {
                case .message(_, _, _, _, let text, _, _, _, _, _, _, _, _):
                    guard text.contains("(thread:") else { return [] }
                    return text.matches(of: /\(thread:([^)\s]+)\)/).map { String($0.output.1) }
                case .question(_, _, let q) where q.state == "open" && !q.thread.isEmpty:
                    return [q.thread]
                default:
                    return []
                }
            })
        let sight = FeedSight(
            inThread: inThread, inTurn: live?.thread?.inTurn ?? false, failedThread: live?.thread?.state == "failed",
            openThought: marks.openThought, tagged: tagged, pulls: pulls)
        let sent: [Int: [Int]] = inThread || !Voices.on ? [:] : SentTo.rows(rows.map(FeedEntry.sentKind))
        let reports = inThread || !Voices.on ? nil : ReportFold.plan(rows.map(FeedEntry.reportKind))
        let entries = FeedEntry.list(rows, layout: layout, sight: sight, sent: sent, reports: reports)
        let continued = FeedLayout.continued(entries, rows: rows)
        let lastAgent = inThread ? rows.last { if case .item(.agent) = $0 { true } else { false } }?.id : nil
        let found = FindInChat.shared.found(in: stream)
        FeedStack(rows: entries.count) {
            ForEach(entries) { e in
                // One view for each entry, whatever it holds: a stack whose rows may each be none, one or two views
                // has to walk every row before it to place the ones on screen.
                VStack(alignment: .leading, spacing: 12) {
                    if let ts = e.mark { TimeMark(ts: ts) }
                    if !e.alone {
                        FeedRowView(
                            row: rows[e.index], stream: stream, project: project, inThread: inThread, marks: marks, live: live,
                            tagged: tagged, continued: continued.contains(e.id), report: e.report
                        )
                        .modifier(FoundFill(on: e.id == found))
                    }
                    if !e.froms.isEmpty || !e.sent.isEmpty { threadLines(e, rows) }
                    if e.id == lastAgent { gitRow }
                }
                .modifier(FoundMark(id: e.id))
                .id(e.anchor)
            }
            if lastAgent == nil { gitRow }
            if let live, let t = live.thread {
                tail(t, live: live, rows: rows, marks: marks)
            } else if working, !marks.streaming {
                // The chat draws no tool rows, so the bubble names the running step.
                ActivityLine(since: max(workingSince, marks.lastTs ?? 0), step: Marks.runningStep(rows), sendingTo: marks.sendingTo)
                    .id("activity")
            } else if !working, !inThread, Marks.asks(rows) {
                WaitingBubble()
            }
        }
        .region("feed")
        .onGeometryChange(for: CGFloat.self) {
            ($0.size.width / 10).rounded() * 10
        } action: {
            width = $0
        }
        .environment(\.feedWidth, width)
        .environment(\.gitPlace, GitPlace(project: project, stream: stream, pulls: pulls))
    }

    /// Under the coordinator's answer, one line for each thread that reported and each it sent words to.
    private func threadLines(_ e: FeedEntry, _ rows: [FeedRow]) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            ForEach(e.froms, id: \.self) { i in
                if case .item(.message(let id, let ts, _, _, _, _, _, _, _, _, let thread, let title, _)) = rows[i] {
                    ThreadLine(target: ThreadTarget(thread: thread, kind: .report, message: id, ts: ts), title: title)
                }
            }
            ForEach(ReportFold.latest(e.sent.map { RelayNote(rows[$0])?.thread ?? "" }).map { e.sent[$0] }, id: \.self) { i in
                if let r = RelayNote(rows[i]) {
                    ThreadLine(target: ThreadTarget(thread: r.thread, kind: .sent, message: r.id, ts: r.ts), title: r.title)
                }
            }
        }
        .padding(.top, -6)
    }

    /// A thread's pull requests and how much it changes, under its last message.
    @ViewBuilder
    private var gitRow: some View {
        if inThread, let t = live?.thread { GitRow(thread: t) }
    }

    /// The newest thing that moves: the presence bubble, or the failure block.
    @ViewBuilder
    private func tail(_ t: ThreadVm, live: ThreadLive, rows: [FeedRow], marks: Marks) -> some View {
        if t.state == "failed" {
            FailureBlock(
                ts: marks.failedAt ?? t.updatedMs, title: t.reason.isEmpty ? (marks.failure ?? "The run failed") : t.reason,
                step: live.plan.first(where: PlanCard.isNow)?.text ?? "", header: false, retry: live.retry, log: live.log)
        } else if t.state == "needs_you" {
            // The thread page says it in its capsule and status line.
            EmptyView()
        } else if t.inTurn, !marks.streaming, !rows.contains(where: Marks.isRunningTools) {
            ActivityLine(since: marks.lastTs ?? t.updatedMs, sendingTo: marks.sendingTo, waitingOn: live.machine)
                .id("activity")
        }
    }
}

/// Where the feed adds a time mark, and which messages follow one from the same speaker, so they carry no label of
/// their own (design system 46, 68, 70 and 73).
struct FeedLayout {
    var timeMarks: [String: Int64] = [:]

    /// Ten minutes between groups; UI tests shrink it (E2E_TIME_MARK_SECONDS) to show a time mark without waiting.
    nonisolated static var markGapMs: Int64 {
        #if DEBUG
            if let s = ProcessInfo.processInfo.environment["E2E_TIME_MARK_SECONDS"].flatMap(Int64.init) { return s * 1000 }
        #endif
        return 600_000
    }

    init(rows: [FeedRow], inThread: Bool) {
        guard !inThread else { return }
        var lastTs: Int64?
        for r in rows {
            guard case .item(let it) = r else { continue }
            if let l = lastTs, it.tsMs - l > Self.markGapMs { timeMarks[r.id] = it.tsMs }
            lastTs = it.tsMs
        }
    }

    /// The entries that continue a run (`Runs`), read over what the feed draws: a row that draws nothing is passed
    /// over, and a "Sent to" row ends the run it follows.
    static func continued(_ entries: [FeedEntry], rows: [FeedRow]) -> Set<String> {
        var speakers: [String] = []
        var ids: [String] = []
        var marked: Set<Int> = []
        for e in entries {
            if e.mark != nil { marked.insert(speakers.count) }
            speakers.append(e.alone ? "" : speaker(rows[e.index]))
            ids.append(e.id)
            if !e.sent.isEmpty || !e.froms.isEmpty, !e.alone {
                speakers.append("")
                ids.append("")
            }
        }
        return Set(Runs.continued(speakers, marked: marked).map { ids[$0] })
    }

    /// Whose message a row is: the coordinator (its answers, and its notes in a thread), a thread, or no one.
    private static func speaker(_ r: FeedRow) -> String {
        guard case .item(let it) = r else { return "" }
        switch it {
        case .message(_, _, let author, _, _, _, _, _, _, _, let thread, _, _):
            if author == "coordinator" { return "coordinator" }
            return author == "thread" && !thread.isEmpty ? "thread:\(thread)" : ""
        case .you(_, _, _, _, let author, _, _):
            return author == "coordinator" ? "coordinator" : ""
        default:
            return ""
        }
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
    /// Who the turn's newest message is on its way to, while that relay is the last thing in the feed.
    var sendingTo = ""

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
            if inTurn, case .relay(_, _, let thread, let title, _) = last {
                sendingTo = thread.isEmpty ? "the coordinator" : title.isEmpty ? "the thread" : title
            }
            if inTurn, case .message(let id, _, let author, _, _, _, _, _, _, _, _, _, _) = last, author == "coordinator" { streaming = true; streamingId = id }
        }
        if !inTurn { openThought = "" }
    }

    /// What the newest running call is doing, in the words of its step row.
    static func runningStep(_ rows: [FeedRow]) -> String {
        guard case .calls(_, let es)? = rows.last, let t = es.compactMap(\.call).last(where: \.running) else { return "" }
        return Act.step(t)
    }

    /// The feed ends on a question still open.
    static func asks(_ rows: [FeedRow]) -> Bool {
        if case .item(.question(_, _, let q))? = rows.last { return q.state == "open" }
        return false
    }

    static func isRunningTools(_ r: FeedRow) -> Bool {
        if case .calls(_, let es) = r { return es.contains { $0.call?.running == true } }
        return false
    }
}
