import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct InboxScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let inbox = client.inbox()
        let items = inbox.items
        let found = nav.inboxItem.flatMap { id in items.first { $0.isNamed(id) } }
        let shown = found ?? items.first
        let bar = BarName(name: "Inbox", plain: true, lead: 12)
        let place: NothingPlace = Kit.wide ? .middle : .rest
        Loading(ready: inbox.loaded, failed: client.loadFailure("the Inbox", loaded: inbox.loaded, model: model, place: place, bar: bar)) {
            if let shown {
                TimelineView(.periodic(from: .now, by: 30)) { _ in
                    if Kit.wide {
                        InboxDesk(items: items, shown: shown, picked: found != nil, ask: ask(Queue(items: items, shown: shown))) { remove($0, Queue(items: items, shown: shown)) }
                    } else {
                        InboxList(items: items, shown: shown, ask: ask(Queue(items: items, shown: shown))) { remove($0, Queue(items: items, shown: shown)) }
                    }
                }
            } else {
                Nothing("Nothing needs you", mood: .sleep, place: place).region("inbox-clear").bar(bar)
            }
        } skeleton: {
            ThreadBones().bar(bar)
        }
        .screen()
        .tabPage()
        .region("inbox")
        .onChange(of: inbox.loaded && nav.inboxItem != nil && found == nil) { _, missing in if missing { nav.inboxItem = nil } }
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }

    private struct Queue {
        let items: [InboxItem]
        let shown: InboxItem

        func after(_ item: InboxItem) -> InboxItem? {
            guard let at = items.firstIndex(where: { $0.id == item.id }) else { return nil }
            return items.indices.contains(at + 1) ? items[at + 1] : at > 0 ? items[at - 1] : nil
        }
    }

    private func pass(_ item: InboxItem, _ queue: Queue) {
        if item.id == queue.shown.id { nav.inboxItem = queue.after(item)?.id }
    }

    private func remove(_ item: InboxItem, _ queue: Queue) {
        guard let refusal = item.refusal else { return }
        hold(item, refusal, "Deleted", queue)
    }

    private func hold(_ item: InboxItem, _ params: Params, _ words: String, _ queue: Queue) {
        withAnimation(.settle) {
            pass(item, queue)
            Later.shared.hold(item.id, words, model: model, onUndo: { [nav] in nav.inboxItem = item.id }) { [model] in
                try await model.stepped(params)
            }
        }
    }

    private func decide(_ item: InboxItem, _ a: ApprovalVm, allows: Bool, scope: String, _ queue: Queue) {
        let (words, params) = (a.words, a.answer(allows: allows, scope: scope))
        model.haptic(allows ? .success : .warning)
        guard a.action == "pair", allows else {
            hold(item, params, allows ? words.allowed : words.denied, queue)
            return
        }
        Task {
            do {
                try await model.stepped(params)
                withAnimation(.settle) { pass(item, queue) }
                model.show(words.allowed)
            } catch {
                if !(error is CancellationError) { model.show(error.localizedDescription) }
            }
        }
    }

    private func ask(_ queue: Queue) -> (InboxItem, AskHead) -> ItemAsk {
        { item, head in
            ItemAsk(
                item: item, head: head, undone: { [nav] in nav.inboxItem = item.id }, answered: { withAnimation(.settle) { pass(item, queue) } },
                decide: { a, allows, scope in decide(item, a, allows: allows, scope: scope, queue) })
        }
    }
}
