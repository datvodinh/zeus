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
        Loading(ready: inbox.loaded, failed: client.loadFailure("the Inbox", loaded: inbox.loaded, model: model)) {
            if let shown {
                TimelineView(.periodic(from: .now, by: 30)) { _ in
                    if Kit.wide {
                        InboxDesk(items: items, shown: shown, picked: found != nil, ask: ask(items, shown), remove: { remove($0, items, shown) })
                    } else {
                        InboxList(items: items, shown: shown, ask: ask(items, shown), remove: { remove($0, items, shown) })
                    }
                }
            } else {
                Nothing("Nothing needs you", mood: .sleep).region("inbox-clear").bar(BarName(name: "Inbox", plain: true))
            }
        } skeleton: {
            ThreadBones().bar(BarName(name: "Inbox", plain: true))
        }
        .screen()
        .tabPage()
        .region("inbox")
        .onChange(of: inbox.loaded && nav.inboxItem != nil && found == nil) { _, missing in if missing { nav.inboxItem = nil } }
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }

    private func pass(_ item: InboxItem, _ items: [InboxItem], _ shown: InboxItem?) {
        guard item.id == shown?.id, let at = items.firstIndex(where: { $0.id == item.id }) else { return }
        nav.inboxItem = (items.indices.contains(at + 1) ? items[at + 1] : at > 0 ? items[at - 1] : nil)?.id
    }

    private func remove(_ item: InboxItem, _ items: [InboxItem], _ shown: InboxItem?) {
        guard let refusal = item.refusal else { return }
        hold(item, refusal, "Deleted", items, shown)
    }

    private func hold(_ item: InboxItem, _ params: Params, _ words: String, _ items: [InboxItem], _ shown: InboxItem?) {
        withAnimation(.settle) {
            pass(item, items, shown)
            Later.shared.hold(item.id, words, model: model, onUndo: { [nav] in nav.inboxItem = item.id }) { [model] in
                try await model.stepped(params)
            }
        }
    }

    private func decide(_ item: InboxItem, _ a: ApprovalVm, allows: Bool, scope: String, _ items: [InboxItem], _ shown: InboxItem?) {
        let (words, params) = (a.words, a.answer(allows: allows, scope: scope))
        model.haptic(allows ? .success : .warning)
        guard a.action == "pair", allows else { return hold(item, params, allows ? words.allowed : words.denied, items, shown) }
        Task {
            do {
                try await model.stepped(params)
                withAnimation(.settle) { pass(item, items, shown) }
                model.show(words.allowed)
            } catch {
                if !(error is CancellationError) { model.show(error.localizedDescription) }
            }
        }
    }

    private func ask(_ items: [InboxItem], _ shown: InboxItem) -> (InboxItem, AskHead) -> ItemAsk {
        { item, head in
            ItemAsk(
                item: item, head: head, undone: { [nav] in nav.inboxItem = item.id }, answered: { withAnimation(.settle) { pass(item, items, shown) } },
                decide: { a, allows, scope in decide(item, a, allows: allows, scope: scope, items, shown) })
        }
    }
}
