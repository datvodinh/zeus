import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct InboxDesk: View {
    private static let list: CGFloat = 304

    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.pageRoom) private var page
    let items: [InboxItem]
    let shown: InboxItem
    let picked: Bool
    let ask: (InboxItem, AskHead) -> ItemAsk
    let remove: (InboxItem) -> Void
    @State private var tight = false
    @State private var room = PaneRoom()
    @State private var lines = PageLines(widest: FeedStand.widest)
    @FocusState private var focused: Bool

    var body: some View {
        HStack(spacing: 0) {
            if !tight || !picked { list.frame(maxWidth: tight ? .infinity : Self.list) }
            if !tight || picked {
                OpenItem(item: shown, ask: AnyView(ask(shown, AskHead())), remove: { remove(shown) }, back: tight ? { nav.inboxItem = nil } : nil)
                    .environment(\.paneRoom, room)
                    .environment(\.pageRoom, page.map { lines.room($0.wide - (tight ? 8 : Self.list) - DeskSheet.side, under: $0.under) })
                    .padding(.leading, tight ? 8 : 0)
            }
        }
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            tight = $0 < 620
            room.width = $0 - ($0 < 620 ? 8 : Self.list)
        }
    }

    private var list: some View {
        ScrollView {
            LazyVStack(spacing: 0) {
                ForEach(items) { item in row(item).transition(.opacity) }
            }
            .padding(.horizontal, 8)
            .padding(.top, Kit.pick(4, pad: 4, mac: 8))
            .padding(.bottom, 12)
            .animation(.settle, value: items.map(\.id))
        }
        .scrollIndicators(.never)
        .focusable()
        .focusEffectDisabled()
        .focused($focused)
        .onKeyPress(.downArrow) { move(1) }
        .onKeyPress(.upArrow) { move(-1) }
        .onKeyPress(keys: [.delete, .deleteForward]) { _ in
            remove(shown)
            return .handled
        }
        .onAppear { focused = Kit.pointer }
        .modifier(TopFade())
        .region("inbox-list")
        .bar(BarName(name: "Inbox", plain: true, lead: 12))
    }

    private func row(_ item: InboxItem) -> some View {
        let about = item.about
        return Button {
            nav.inboxItem = item.id
            focused = true
        } label: {
            HStack(alignment: .top, spacing: 10) {
                Face(about.project.isEmpty ? nil : model.look(about.project), mood: .ask, size: Kit.pick(32, pad: 32, mac: 28)).padding(.top, 1)
                VStack(alignment: .leading, spacing: 1) {
                    HStack(spacing: 8) {
                        Text(about.from).foregroundStyle(Theme.text2).lineLimit(1).frame(maxWidth: .infinity, alignment: .leading)
                        Text(Fmt.age(item.createdMs)).monospacedDigit().foregroundStyle(Theme.text3)
                    }
                    .words(.small)
                    Text(about.ask).words(.strong).foregroundStyle(Theme.text).lineLimit(2).multilineTextAlignment(.leading)
                }
            }
            .padding(.horizontal, 10)
            .padding(.top, 9)
            .padding(.bottom, 10)
        }
        .buttonStyle(.row(Kit.now.radius.row, on: item.id == shown.id))
        .contextMenu { Button("Delete", role: .destructive) { remove(item) }.accessibilityIdentifier("hold-delete-inbox") }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(item.id == shown.id ? .isSelected : [])
        .accessibilityIdentifier("inbox-row")
    }

    private func move(_ by: Int) -> KeyPress.Result {
        guard let at = items.firstIndex(where: { $0.id == shown.id }), items.indices.contains(at + by) else { return .handled }
        nav.inboxItem = items[at + by].id
        return .handled
    }
}

private struct OpenItem: View {
    @Environment(Nav.self) private var nav
    let item: InboxItem
    let ask: AnyView
    let remove: () -> Void
    let back: (() -> Void)?

    var body: some View {
        let about = item.about
        let inbox = InInbox(ask: ask, menu: AnyView(menu(about)), back: back)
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
                    .bar(BarName(name: about.from, back: back)) {
                    } buttons: {
                        menu(about)
                    }
            }
        }
        .id(item.id)
        .modifier(TopFade())
        .modifier(DeskSheet())
        .environment(\.barPlace, .panel)
        .transition(.opacity)
        .region("approval-detail")
    }

    private func menu(_ about: InboxItem.About) -> some View {
        MoreMenu(id: "item-more") {
            if !about.thread.isEmpty {
                Button("Open Thread") { nav.open(.thread(about.thread)) }.accessibilityIdentifier("item-thread")
                Divider()
            } else if !about.project.isEmpty {
                Button("Open Project") { nav.open(.chat(about.project)) }.accessibilityIdentifier("item-project")
                Divider()
            }
            Button("Delete", role: .destructive, action: remove).accessibilityIdentifier("item-delete")
        }
    }
}
