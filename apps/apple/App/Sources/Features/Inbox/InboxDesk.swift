import AppRules
import ClientKit
import Components
import DesignSystem
import SwiftUI

/// What is open of the Inbox: the chat or the thread that asks, with its question in the place of the message box, or a page of
/// its own (`InboxAlone`). All else that waits is in the list beside it (`InboxColumn`).
struct InboxDesk: View {
    @Environment(Nav.self) private var nav
    let queue: InboxQueue
    /// How high the question's box is.
    @Binding var box: CGFloat

    var body: some View {
        let item = queue.shown
        let about = item.about
        ZStack {
            Group {
                if about.alone {
                    alone(item, about)
                } else if about.thread.isEmpty {
                    ChatScreen(project: about.project, inbox: inbox(item, about))
                } else {
                    ThreadScreen(id: about.thread, inbox: inbox(item, about))
                }
            }
            .id(item.id)
            .modifier(TopFade())
            .transition(.opacity)
            .region("approval-detail")
        }
    }

    private func inbox(_ item: InboxItem, _ about: InboxItem.About) -> InInbox {
        let ask = queue.ask(item, AskHead()).onGeometryChange(for: CGFloat.self) {
            $0.size.height
        } action: {
            box = $0
        }
        return InInbox(ask: AnyView(ask), menu: AnyView(menu(item, about)))
    }

    private func alone(_ item: InboxItem, _ about: InboxItem.About) -> some View {
        let name = about.machine.isEmpty ? about.from : about.machine
        return InboxAlone(ask: queue.ask(item, AskHead(alone: true)))
            .bar(BarName(name: name, look: Look(hat: "classic", color: "clear"), feeds: true)) {
                if !about.kind.isEmpty { Text(about.kind) }
            } buttons: {
                menu(item, about)
            }
    }

    private func menu(_ item: InboxItem, _ about: InboxItem.About) -> some View {
        MoreMenu(id: "item-more") {
            if !about.thread.isEmpty {
                Button("Open Thread") { nav.open(.thread(about.thread)) }.accessibilityIdentifier("item-thread")
                Divider()
            } else if !about.project.isEmpty {
                Button("Open Project") { nav.open(.chat(about.project)) }.accessibilityIdentifier("item-project")
                Divider()
            }
            Button("Delete", role: .destructive) { queue.remove(item) }.accessibilityIdentifier("item-delete")
        }
    }
}
