import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// What waits for you and which of it is open, with all you can do about each. After that the next one is open.
@MainActor
struct InboxQueue {
    let model: AppModel
    let nav: Nav
    let items: [InboxItem]
    let shown: InboxItem

    /// None when nothing waits.
    init?(_ items: [InboxItem], model: AppModel, nav: Nav) {
        guard let at = InboxTurn.shown(items.map(\.names), open: nav.inboxItem, next: nav.inboxNext) else { return nil }
        (self.items, self.shown, self.model, self.nav) = (items, items[at], model, nav)
    }

    func remove(_ item: InboxItem) { hold(item, item.refusal, "Deleted") }

    func ask(_ item: InboxItem, _ head: AskHead) -> ItemAsk {
        ItemAsk(
            item: item, head: head, undone: { [nav] in nav.inboxItem = item.id }, leaves: { pass(item) },
            decide: { a, allows, scope in decide(item, a, allows: allows, scope: scope) }, close: { remove(item) })
    }

    private func after(_ item: InboxItem) -> String? { InboxTurn.next(after: item.id, in: items.map(\.id)) }

    /// Opens the next one in the same step in which this one leaves the list.
    private func pass(_ item: InboxItem) { if item.id == shown.id { nav.inboxItem = after(item) } }

    private func hold(_ item: InboxItem, _ params: Params, _ words: String) {
        withAnimation(.settle) {
            pass(item)
            Later.shared.hold(item.id, words, project: item.about.project, model: model, onUndo: { [nav] in nav.inboxItem = item.id }) { [model] in
                try await model.stepped(params)
            }
        }
    }

    private func decide(_ item: InboxItem, _ a: ApprovalVm, allows: Bool, scope: String) {
        let (words, params) = (a.words, a.answer(allows: allows, scope: scope))
        model.haptic(allows ? .success : .warning)
        guard a.action == "pair", allows else {
            hold(item, params, allows ? words.allowed : words.denied)
            return
        }
        // The machine can leave the list before the answer is back: what follows it is known by then.
        let next = after(item)
        if item.id == shown.id {
            nav.inboxItem = item.id
            nav.inboxNext = next
        }
        Task {
            do {
                try await model.stepped(params)
                withAnimation(.settle) { if nav.inboxItem == item.id { nav.inboxItem = next } }
                model.show(words.allowed)
            } catch {
                if !(error is CancellationError) { model.show(error.localizedDescription) }
            }
        }
    }
}
