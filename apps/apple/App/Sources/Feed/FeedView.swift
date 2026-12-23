import ClientKit
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct FeedView<End: View, Aside: View>: View {
    @Environment(Client.self) private var client
    @Environment(\.ground) private var ground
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
    @ViewBuilder let end: End
    @ViewBuilder let aside: Aside
    @State private var opened = OpenSteps()
    @State private var arrivals = Arrivals()

    private struct Row: Identifiable {
        let id: String
        let turn: Turn
        var continued = false
    }

    var body: some View {
        let rows = rows
        let asking = asking
        let hand = rows.last { $0.turn.isRunning }?.turn.id
        let found = FindInChat.shared.found(in: stream)
        FeedStack(rows: rows.count) {
            ForEach(rows) { row in
                FeedTurn(turn: row.turn, continued: row.continued, live: row.turn.isOpen ? live : FeedLive(), asking: row.turn.asked(asking))
                    .modifier(FoundFill(on: row.turn.id == found))
                    .modifier(FoundMark(id: row.turn.id))
                    .modifier(Arriving(id: row.id, arrivals: arrivals))
            }
            if let thread { ChangeRows(t: thread) }
            end
            Tail(now: now, look: look, open: hand.map(opened.has) ?? false, onOpen: hand.map { id in { toggle(id) } }) { aside }
        }
        .environment(opened)
        .environment(\.reading, ground == .pane ? .pane : .chat)
        .environment(\.feedPlace, FeedPlace(project: project, stream: stream, pulls: pulls, titles: Dictionary(threads.map { ($0.id, $0.title) }) { a, _ in a }))
        .onChange(of: loaded, initial: true) { _, loaded in if loaded { arrivals.open(rows.map(\.id)) } }
        .region("feed")
    }

    private var rows: [Row] {
        let actions = MessageActions.shared
        let kept = items.filter { it in !actions.isGone(it.itemId) && (it.marks?.deleted != true || actions.waits(it.itemId)) }
        let turns = FeedRows.list(kept, inThread: thread != nil, held: Answers.shared.isHeld)
        let landed = posts.isEmpty ? [:] : client.outbox.landed(project, in: items)
        let waiting = Set(landed.values)
        let rows = turns.enumerated().map { i, turn in
            Row(id: landed[turn.id] ?? client.outbox.key(turn.id), turn: turn, continued: turn.follows(i > 0 ? turns[i - 1] : nil))
        }
        return rows + posts.filter { !waiting.contains($0.id) }.map { Row(id: $0.id, turn: .post($0)) }
    }

    private var asking: Set<String> { Set(items.openQuestions.map(\.thread)) }

    private func toggle(_ id: String) { withAnimation(.settle) { opened.set(id, !opened.has(id)) } }
}

private struct FeedTurn: View {
    let turn: Turn
    let continued: Bool
    let live: FeedLive
    let asking: Set<String>

    var body: some View {
        VStack(alignment: .leading, spacing: FeedStack<EmptyView>.gap) {
            if MessageActions.shared.waits(turn.id) {
                DeletedLine(id: turn.id, theirs: !turn.isYours)
            } else {
                FeedItem(turn: turn, continued: continued, live: live, asking: asking).equatable()
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

extension Turn {
    fileprivate func asked(_ asking: Set<String>) -> Set<String> {
        if case .threads(_, let threads) = self { asking.intersection(threads.map(\.id)) } else { [] }
    }
}

@MainActor
final class Arrivals {
    private var seen: Set<String>?

    func open(_ ids: [String]) { if seen == nil { seen = Set(ids) } }

    func isNew(_ id: String) -> Bool { seen.map { !$0.contains(id) } ?? false }

    func saw(_ id: String) { seen?.insert(id) }
}

private struct Arriving: ViewModifier {
    let id: String
    let arrivals: Arrivals
    @State private var here: Bool

    init(id: String, arrivals: Arrivals) {
        self.id = id
        self.arrivals = arrivals
        _here = State(initialValue: !arrivals.isNew(id))
    }

    func body(content: Content) -> some View {
        content
            .opacity(here ? 1 : 0)
            .offset(y: here ? 0 : 14)
            .onAppear {
                arrivals.saw(id)
                if !here { withAnimation(.settle) { here = true } }
            }
    }
}
