import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct InboxList: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let items: [InboxItem]
    let shown: InboxItem
    let ask: (InboxItem, AskHead) -> ItemAsk
    let remove: (InboxItem) -> Void

    var body: some View {
        List {
            ForEach(items) { item in
                ZStack(alignment: .top) {
                    if item.id == shown.id { open(item).transition(Self.goes(.easeOut(duration: 0.12))) } else { row(item).transition(Self.goes(nil)) }
                }
                .frame(maxWidth: .infinity, alignment: .top)
                .clippedHigh()
                .modifier(BareRow())
                .modifier(Removes { remove(item) })
            }
        }
        .listStyle(.plain)
        .environment(\.defaultMinListRowHeight, 0)
        .contentMargins(.bottom, 40, for: .scrollContent)
        .scrollDismissesKeyboard(.interactively)
        .animation(.settle, value: items.map(\.id))
        .animation(.settle, value: shown.id)
        .region("inbox-list")
        .bar(BarName(name: "Inbox", plain: true))
    }

    /// The list puts every row at its new place at once: the words of the row that opens would lie over the card that closes.
    private static func goes(_ how: Animation?) -> AnyTransition {
        .asymmetric(insertion: .opacity.animation(.fade.delay(0.06)), removal: .opacity.animation(how))
    }

    private func open(_ item: InboxItem) -> some View {
        let about = item.about
        let look = about.project.isEmpty ? nil : model.look(about.project)
        return ask(item, AskHead(look: look, who: about.from, at: Fmt.age(item.createdMs), opens: opens(about)))
            .card(Kit.now.radius.ask)
            .padding(.horizontal, 16)
            .padding(.bottom, 10)
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("approval-detail")
    }

    private func opens(_ about: InboxItem.About) -> (() -> Void)? {
        if !about.thread.isEmpty { return { nav.open(.thread(about.thread)) } }
        return about.project.isEmpty ? nil : { nav.open(.chat(about.project)) }
    }

    private func row(_ item: InboxItem) -> some View {
        let about = item.about
        return Button {
            withAnimation(.settle) { nav.inboxItem = item.id }
        } label: {
            HStack(alignment: .top, spacing: 13) {
                Face(about.project.isEmpty ? nil : model.look(about.project), mood: .ask, size: 44)
                VStack(alignment: .leading, spacing: 0) {
                    Text(about.ask).words(.strong).foregroundStyle(Theme.text).lineLimit(2)
                    Text(about.from).words(.sub).foregroundStyle(Theme.text2).lineLimit(1)
                }
                .multilineTextAlignment(.leading)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.top, 1)
                Text(Fmt.age(item.createdMs)).words(.sub).monospacedDigit().foregroundStyle(Theme.text3).padding(.top, 2)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
        }
        .buttonStyle(.row)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("inbox-row")
    }
}

struct Removes: ViewModifier {
    let remove: () -> Void

    func body(content: Content) -> some View {
        content
            .swipeActions(edge: .trailing, allowsFullSwipe: true) {
                Button("Delete", role: .destructive, action: remove).accessibilityIdentifier("item-delete")
            }
            .contextMenu { Button("Delete", role: .destructive, action: remove).accessibilityIdentifier("hold-delete-inbox") }
    }
}
