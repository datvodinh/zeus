import ClientKit
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct FeedView<End: View, Aside: View>: View {
    @Environment(Client.self) private var client
    @Environment(\.slim) private var slim
    @Environment(\.feedStand) private var stand
    let items: [Item]
    let stream: String
    let project: String
    let look: Look
    let now: Now
    let live: FeedLive
    var loaded = true
    var thread: ThreadVm?
    var threads: [ThreadVm] = []
    var pulls: [PullVm] = []
    var posts: [Outbox.Item] = []
    var endId = ""
    @ViewBuilder let end: End
    @ViewBuilder let aside: Aside
    @State private var opened = OpenSteps()
    @State private var arrivals = Arrivals()

    private struct Row: Identifiable {
        let id: String
        let turn: Turn
        var continued = false
        var waits = false
    }

    var body: some View {
        let rows = drawn()
        let most = stand?.most ?? .infinity
        let asking = items.asking
        let hand = rows.last { $0.turn.isRunning }?.turn.id
        let found = FindInChat.shared.found(in: stream)
        VStack(alignment: .leading, spacing: 0) {
            FeedStack(rows: rows.count) {
                ForEach(rows) { row in
                    FeedTurn(turn: row.turn, continued: row.continued, waits: row.waits, live: row.turn.isOpen ? live : FeedLive(), asking: row.turn.asked(asking))
                        .modifier(FoundFill(on: row.turn.id == found))
                        .modifier(FoundMark(id: row.turn.id))
                        .modifier(Rides(id: row.id, arrivals: arrivals, most: most))
                }
                if let thread { ChangeRows(t: thread).modifier(StaysPut()) }
                if endId.isEmpty { end.modifier(StaysPut()) } else { end.modifier(Rides(id: endId, arrivals: arrivals, most: most)).id(endId) }
            }
            Tail(now: now, look: look, arrivals: arrivals, open: hand.map(opened.has) ?? false, onOpen: hand.map { id in { toggle(id) } }) { aside }
        }
        .environment(opened)
        .environment(\.reading, slim ? .pane : .chat)
        .environment(\.feedPlace, FeedPlace(project: project, stream: stream, pulls: pulls, titles: Dictionary(threads.map { ($0.id, $0.title) }) { a, _ in a }))
        .onChange(of: loaded, initial: true) { _, loaded in if loaded { arrivals.open(rows.map(\.id) + [endId]) } }
        .onAppear { if loaded { arrivals.open(rows.map(\.id) + [endId]) } }
        .onDisappear(perform: arrivals.closes)
        .onChange(of: rows.last?.id, initial: true) { _, last in stand?.last = last }
        .onChange(of: rows.reduce(0) { $0 + $1.turn.size }) { was, now in stand?.grows(was, now) }
        .region("feed")
    }

    /// The rows it draws now. Those on the page wait for what is new at the end.
    private func drawn() -> [Row] {
        let rows = rows
        arrivals.draws(rows.map(\.id) + (endId.isEmpty ? [] : [endId]))
        return rows
    }

    private var rows: [Row] {
        let actions = MessageActions.shared
        let failed = thread.flatMap { $0.phase() == .failed ? $0.reason : nil } ?? ""
        let kept = items.filter { it in !actions.isGone(it.itemId) && (it.marks?.deleted != true || actions.waits(it.itemId)) }.without(failed)
        let landed = posts.isEmpty ? [:] : client.outbox.landed(project, in: items)
        let there = Set(landed.values)
        let turns = FeedRows.list(kept, posts: posts.filter { !there.contains($0.id) }, inThread: thread != nil, held: Answers.shared.isHeld)
        let after = thread == nil ? [] : kept.afterStep(inTurn: live.inTurn && !live.blocked)
        let key = { (id: String) in landed[id] ?? client.outbox.key(id) }
        return turns.enumerated().map { i, turn in
            let id = if case .time(let of, _, _) = turn { "time:\(key(of))" } else { key(turn.id) }
            return Row(id: id, turn: turn, continued: turn.follows(i > 0 ? turns[i - 1] : nil), waits: after.contains(turn.id))
        }
    }

    private func toggle(_ id: String) {
        #if DEBUG && os(iOS)
            ChromeProbe.shared.folds()
        #endif
        withTransaction(.feed) { opened.set(id, !opened.has(id)) }
    }
}

private struct FeedTurn: View {
    let turn: Turn
    let continued: Bool
    let waits: Bool
    let live: FeedLive
    let asking: Set<String>

    var body: some View {
        #if os(macOS)
            // swiftlint:disable:next redundant_discardable_let - a view builder takes no other statement
            let _ = MacTrial.note("row:\(turn.trialName)")
            if MacTrial.words.contains("plain") {
                Text(verbatim: turn.trialWords).frame(maxWidth: .infinity, alignment: .leading)
            } else {
                whole
            }
        #else
            whole
        #endif
    }

    private var whole: some View {
        VStack(alignment: .leading, spacing: 0) {
            if MessageActions.shared.waits(turn.id) {
                DeletedLine(id: turn.id, theirs: !turn.isYours).transition(.swap)
            } else {
                FeedItem(turn: turn, continued: continued, waits: waits, live: live, asking: asking).equatable().transition(.swap)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

extension Turn {
    fileprivate var trialWords: String {
        switch self {
        case .item(.message(_, _, _, _, let text, _, _, _, _, _, _, _, _)), .item(.you(_, _, let text, _, _, _, _)), .item(.agent(_, _, let text, _)): text
        case .time: "Today"
        default: "Something else that is one line long"
        }
    }

    fileprivate var trialName: String {
        let name = String(describing: self).prefix { $0 != "(" }
        guard case .item(let it) = self else { return String(name) }
        return "\(String(describing: it).prefix { $0 != "(" }):\(trialWords.count)"
    }

    fileprivate func asked(_ asking: Set<String>) -> Set<String> {
        if case .threads(_, let threads) = self { asking.intersection(threads.map(\.id)) } else { [] }
    }
}
