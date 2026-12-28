import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// What is open of the Inbox: the chat or the thread that asks, with its question in the place of the message box. All else
/// that waits is in the list beside it (`InboxColumn`).
struct InboxDesk: View {
    @Environment(Nav.self) private var nav
    let queue: InboxQueue

    var body: some View {
        let item = queue.shown
        let about = item.about
        let ask = queue.ask(item, AskHead())
        let inbox = InInbox(ask: AnyView(ask), menu: AnyView(menu(item, about)))
        ZStack {
            Group {
                if !about.thread.isEmpty {
                    ThreadScreen(id: about.thread, inbox: inbox)
                } else if !about.project.isEmpty {
                    ChatScreen(project: about.project, inbox: inbox)
                } else {
                    ask.card(Kit.now.radius.ask)
                        .frame(maxWidth: 480)
                        .padding(24)
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                        .bar(BarName(name: about.from)) {
                        } buttons: {
                            menu(item, about)
                        }
                }
            }
            .id(item.id)
            .modifier(TopFade())
            .transition(.opacity)
            .region("approval-detail")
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
