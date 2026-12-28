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
        guard let shown = nav.inboxItem.flatMap({ id in items.first { $0.isNamed(id) } }) ?? items.first else { return nil }
        (self.items, self.shown, self.model, self.nav) = (items, shown, model, nav)
    }

    func remove(_ item: InboxItem) { hold(item, item.refusal, "Deleted") }

    func ask(_ item: InboxItem, _ head: AskHead) -> ItemAsk {
        ItemAsk(
            item: item, head: head, undone: { [nav] in nav.inboxItem = item.id }, answered: { withAnimation(.settle) { pass(item) } },
            decide: { a, allows, scope in decide(item, a, allows: allows, scope: scope) }, close: { remove(item) })
    }

    private func after(_ item: InboxItem) -> InboxItem? {
        guard let at = items.firstIndex(where: { $0.id == item.id }) else { return nil }
        return items.indices.contains(at + 1) ? items[at + 1] : at > 0 ? items[at - 1] : nil
    }

    private func pass(_ item: InboxItem) { if item.id == shown.id { nav.inboxItem = after(item)?.id } }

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
        Task {
            do {
                try await model.stepped(params)
                withAnimation(.settle) { pass(item) }
                model.show(words.allowed)
            } catch {
                if !(error is CancellationError) { model.show(error.localizedDescription) }
            }
        }
    }
}
