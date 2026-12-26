#if os(macOS)
    import AppKit
    import AppRules
    import ClientKit
    import CoreFFI
    import DesignSystem
    import Mochi
    import SwiftUI

    struct MacMenuBar: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        @Environment(\.openWindow) private var openWindow

        var body: some View {
            let item = client.inbox().items.last
            let busy = model.allThreads().filter { $0.phase() == .busy }.sorted { $0.updatedMs > $1.updatedMs }
            VStack(spacing: 0) {
                if let item { asks(item) }
                if !busy.isEmpty {
                    VStack(spacing: 0) { ForEach(busy.prefix(item == nil ? 5 : 3), id: \.id, content: row) }.padding(.top, item == nil ? 0 : 6)
                }
                if item == nil, busy.isEmpty {
                    VStack(spacing: 4) {
                        Face(mood: .sleep, size: 120, seat: .large)
                        Text("Nothing needs you").words(.strong).foregroundStyle(Theme.text)
                    }
                    .padding(.top, 8)
                    .padding(.bottom, 18)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("menubar-quiet")
                }
                Button {
                    MacScenes.front(openWindow)
                } label: {
                    HStack {
                        Text("Open \(AppInfo.product)").words(.body, .medium).foregroundStyle(Theme.text)
                        Spacer()
                        Text(verbatim: "\u{2318}O").font(.role(.small)).tracking(0.44).foregroundStyle(Theme.text3)
                    }
                    .padding(.horizontal, 10)
                    .frame(height: 32)
                }
                .buttonStyle(.row(10))
                .keyboardShortcut("o")
                .padding(.top, 6)
                .accessibilityIdentifier("menubar-open")
            }
            .padding(8)
            .frame(width: 380)
            .environment(\.ground, .pane)
            .region("menubar")
            .task(id: model.projects.map(\.id)) {
                await client.watching([Streams.inbox, Streams.fleet] + model.projects.map { Streams.chat($0.id) })
            }
        }

        private func asks(_ item: InboxItem) -> some View {
            let about = item.about
            let look = about.project.isEmpty ? nil : model.look(about.project)
            let open = { nav.select(.inboxItem(item.id)) }
            return Group {
                if case .question(let q, _) = item {
                    Ask(q: q, from: .inbox, who: about.from, look: look, opens: open, takesKeys: false)
                } else {
                    VStack(alignment: .trailing, spacing: 0) {
                        AskWords(question: about.ask, look: look, who: about.from).opening(open)
                        Button("Open", action: open).buttonStyle(.main)
                    }
                    .padding(12)
                }
            }
            .background(Theme.fillPane, in: Theme.rounded(18))
            .id(item.id)
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("menubar-question")
        }

        private func row(_ t: ThreadVm) -> some View {
            Button {
                nav.select(.thread(t.id))
            } label: {
                HStack(spacing: 10) {
                    Face(model.look(t.project), mood: t.mood(), size: 28)
                    VStack(alignment: .leading, spacing: 0) {
                        Text(t.title).words(.strong).foregroundStyle(Theme.text)
                        Text(t.line()).words(.small).foregroundStyle(Theme.text2)
                    }
                    .lineLimit(1)
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
                .padding(.horizontal, 9)
                .frame(height: 44)
            }
            .buttonStyle(.row(10))
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("menubar-working")
        }
    }

    struct MacMenuBarLabel: View {
        let model: AppModel

        var body: some View {
            let _ = noted("status-item")
            let count = model.client?.inbox().waiting ?? 0
            Image(count > 0 ? "menubar-ask" : "menubar")
                .accessibilityLabel(count > 0 ? "\(AppInfo.product), \(count) waiting" : AppInfo.product)
                .task(id: model.client != nil) { await model.client?.watching([Streams.inbox]) }
                .onChange(of: count, initial: true) { _, n in NSApp.dockTile.badgeLabel = n > 0 ? "\(n)" : nil }
        }
    }
#endif
