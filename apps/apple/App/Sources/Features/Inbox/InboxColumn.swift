import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

/// All that waits for you and nothing else, in the place of the projects. What is open of it fills the page beside (`InboxDesk`).
struct InboxColumn: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @FocusState private var focused: Bool

    var body: some View {
        let queue = InboxQueue(client.inbox().items, model: model, nav: nav)
        TimelineView(.periodic(from: .now, by: 30)) { _ in
            SideColumn(title: nil, keeps: "inbox") {
                if let queue { ForEach(queue.items) { item in row(item, queue).comesIntoSight().transition(.opacity) } }
            } buttons: {
            }
            .animation(.settle, value: queue?.items.map(\.id))
        }
        .focusable()
        .focusEffectDisabled()
        .focused($focused)
        .onKeyPress(.downArrow) { move(1, queue) }
        .onKeyPress(.upArrow) { move(-1, queue) }
        .onKeyPress(keys: [.delete, .deleteForward]) { _ in
            if let queue, nav.tab == .inbox { queue.remove(queue.shown) }
            return .handled
        }
        .onAppear { focused = Kit.pointer }
        .region("inbox-list")
    }

    private func row(_ item: InboxItem, _ queue: InboxQueue) -> some View {
        let (about, on) = (item.about, item.id == queue.shown.id)
        let open = {
            nav.inboxItem = item.id
            focused = true
        }
        return Button(action: open) {
            HStack(alignment: .top, spacing: SideList.gap) {
                Face(about.project.isEmpty ? nil : model.look(about.project), mood: .ask, size: SideList.face)
                VStack(alignment: .leading, spacing: 1) {
                    HStack(spacing: 8) {
                        Text(about.from).foregroundStyle(Theme.text2).lineLimit(1).frame(maxWidth: .infinity, alignment: .leading)
                        Text(Fmt.age(item.createdMs)).monospacedDigit().foregroundStyle(Theme.text3)
                    }
                    .words(.sub)
                    Text(about.ask).words(.strong).foregroundStyle(Theme.text).lineLimit(2).multilineTextAlignment(.leading)
                    if !about.fact.isEmpty {
                        Text(verbatim: about.fact)
                            .font(Theme.code(Role.sub.size - 0.5))
                            .foregroundStyle(Theme.text2)
                            .lineLimit(1)
                            .padding(.top, 2)
                            .accessibilityIdentifier("inbox-fact")
                    }
                }
            }
            .padding(EdgeInsets(top: 11, leading: SideList.lead, bottom: 12, trailing: SideList.trail))
        }
        .buttonStyle(SidePress(on: on, opens: open))
        .contextMenu { Button("Delete", role: .destructive) { queue.remove(item) }.accessibilityIdentifier("hold-delete-inbox") }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("inbox-row")
    }

    private func move(_ by: Int, _ queue: InboxQueue?) -> KeyPress.Result {
        guard let queue, let at = queue.items.firstIndex(where: { $0.id == queue.shown.id }), queue.items.indices.contains(at + by) else { return .handled }
        nav.inboxItem = queue.items[at + by].id
        return .handled
    }
}
