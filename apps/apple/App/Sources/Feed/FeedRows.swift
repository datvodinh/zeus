import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Foundation

enum Turn: Identifiable, Equatable {
    /// One under the coordinator's words, for a thread it started or for what it told one.
    struct Line: Equatable {
        let item: Item
        /// Its place under the others.
        let n: Int
        let last: Bool
        /// Whether words stand over them all.
        let hangs: Bool
        /// Whether it is the end of the feed, where words may still come over it.
        var ends = false

        var hasRoom: Bool { last && (hangs || ends) }
    }

    case item(Item)
    case calls(id: String, entries: [CallEntry])
    case line(Line)
    case time(of: String, at: Int64, first: Bool)
    case post(Outbox.Item)

    var id: String {
        switch self {
        case .item(let it): it.itemId
        case .calls(let id, _): id
        case .line(let line): line.item.itemId
        case .time(let of, _, _): "time:\(of)"
        case .post(let post): post.id
        }
    }

    /// How much there is to read in it. The arrow says New by it, so a turn that only ended is nothing new.
    var size: Int {
        switch self {
        case .time: 0
        case .calls(_, let entries): entries.count
        case .item, .line, .post: 1
        }
    }

    var isYours: Bool {
        switch self {
        case .post, .item(.you): true
        case .item(.message(_, _, let author, _, _, _, _, _, _, _, _, _, _)): author == "human"
        default: false
        }
    }

    var isRunning: Bool {
        if case .calls(_, let entries) = self { entries.contains { $0.call?.running == true } } else { false }
    }

    var isOpen: Bool {
        guard case .calls(_, let entries) = self else { return false }
        if case .thought(_, _, _, nil)? = entries.last { return true }
        return isRunning
    }

    /// Whether lines hang under it, the first of them `next`.
    func holds(_ next: Self?) -> Bool { if case .line(let line)? = next { line.hangs && line.n == 0 } else { false } }

    func follows(_ before: Self?) -> Bool {
        guard case .item(.message(_, _, "thread", _, _, _, _, _, _, _, let thread, _, _)) = self,
            case .item(.message(_, _, "thread", _, _, _, _, _, _, _, let last, _, _))? = before
        else { return false }
        return thread == last
    }
}

extension [Item] {
    /// Without the words a failed thread's card says under them.
    func without(_ reason: String) -> [Item] {
        guard !reason.isEmpty else { return self }
        return map { it in
            guard case .finished(let id, let ts, reason, true, let outputs) = it else { return it }
            return .finished(id: id, tsMs: ts, summary: "", failed: true, outputs: outputs)
        }
    }

    func afterStep(inTurn: Bool) -> Set<String> {
        Set(self[AfterStep.waits(map(\.kind), inTurn: inTurn)].filter { $0.kind == .yours }.map(\.itemId))
    }
}

extension Item {
    fileprivate var kind: AfterStep.Kind {
        switch self {
        case .you(_, _, _, _, let author, _, _): author == "coordinator" ? .told : .yours
        case .agent, .tool, .thought: .work
        default: .other
        }
    }
}

enum FeedRows {
    private static let gap: Int64 = {
        #if DEBUG
            if let s = ProcessInfo.processInfo.environment["E2E_TIME_MARK_SECONDS"].flatMap(Int64.init) { return s * 1000 }
        #endif
        return 3_600_000
    }()

    static func list(_ items: [Item], posts: [Outbox.Item], inThread: Bool, held: (String) -> Bool) -> [Turn] {
        var out: [Turn] = []
        var at: Int64 = -1
        func comes(_ id: String, _ ts: Int64) {
            if at < 0 ? !inThread : ts - at > gap { out.append(.time(of: id, at: ts, first: out.isEmpty)) }
            at = max(at, ts)
        }
        let rows = Feed.rows(items, inThread: inThread).filter { draws($0, inThread: inThread, held: held) }
        for group in FeedHang.groups(rows.map { FeedHang.Row(inThread ? .other : kind($0), at: $0.tsMs) }) {
            comes(rows[group.first].id, rows[group.first].tsMs)
            at = max(at, rows[group.last].tsMs)
            switch group.over.first.map({ rows[$0] }) {
            case .calls(let id, _): out.append(.calls(id: id, entries: group.over.flatMap { rows[$0].entries }))
            case .item(let it): out.append(.item(it))
            case nil: break
            }
            for (n, line) in group.lines.enumerated() {
                guard case .item(let it) = rows[line] else { continue }
                out.append(.line(Turn.Line(item: it, n: n, last: n == group.lines.count - 1, hangs: !group.over.isEmpty)))
            }
        }
        if posts.isEmpty, case .line(var line)? = out.last {
            line.ends = true
            out[out.count - 1] = .line(line)
        }
        for post in posts {
            comes(post.id, post.at)
            out.append(.post(post))
        }
        return out
    }

    private static func kind(_ row: FeedRow) -> FeedHang.Kind {
        switch row {
        case .calls: .steps
        case .item(.thread(_, _, let t)): .line(alone: !t.scheduleLabel.isEmpty)
        case .item(.relay): .line(alone: false)
        case .item(.message(_, _, "coordinator", _, _, _, _, _, _, _, _, _, _)): .words
        case .item: .other
        }
    }

    private static func draws(_ row: FeedRow, inThread: Bool, held: (String) -> Bool) -> Bool {
        switch row {
        case .calls(_, let entries): inThread || entries.contains { $0.call != nil }
        case .item(let it):
            switch it {
            case .tool, .thought: false
            case .started, .artifact: inThread
            case .thread: !inThread
            case .approval(_, _, let a): a.status == "pending"
            case .question(_, _, let q): q.state != "open" || held(q.id)
            case .turnEnd(_, _, let reason): !TurnEnds.words(reason).isEmpty
            // That a thread failed stands on its own page and in the lists. In the chat the coordinator says what it means.
            case .finished(_, _, let summary, let failed, let outputs):
                inThread ? failed && !summary.isEmpty || !outputs.isEmpty : !failed && !(summary.isEmpty && outputs.isEmpty)
            default: true
            }
        }
    }
}

extension FeedRow {
    fileprivate var entries: [CallEntry] { if case .calls(_, let entries) = self { entries } else { [] } }
}
