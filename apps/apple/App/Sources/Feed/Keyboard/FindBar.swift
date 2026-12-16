import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Command F: the one find bar, open in one column at a time (a chat or a thread), and the match it is on.
@MainActor
@Observable
final class FindInChat {
    static let shared = FindInChat()
    /// The column whose bar is open, as its stream.
    private(set) var stream: String?
    var text = ""
    var finder = Finder()
    /// Counts Command F presses, so a press with the bar open puts the cursor back in its field.
    private(set) var asks = 0
    /// The desk: the column you last typed in, where Command F opens.
    var typedIn: Route?

    func open(_ stream: String) {
        if self.stream != stream {
            self.stream = stream
            text = ""
            finder = Finder()
        }
        asks += 1
    }

    func close() {
        stream = nil
        text = ""
        finder = Finder()
    }

    /// The match to fill in this feed, while its bar is open.
    func found(in stream: String) -> String? { self.stream == stream ? finder.current : nil }

    static func column(_ stream: String) -> Route? {
        if stream.hasPrefix("chat:") { return .chat(String(stream.dropFirst("chat:".count))) }
        if stream.hasPrefix("thread:") { return .thread(String(stream.dropFirst("thread:".count))) }
        return nil
    }
}

extension Nav {
    /// Command F: the bar in the chat or thread you are in (`FindPlace`).
    func findInChat() {
        let at =
            desk
            ? FindPlace.desk(chat: tab == .projects ? lastProject : nil, pane: pane ? projectsPath.last : nil, typedIn: FindInChat.shared.typedIn)
            : FindPlace.phone(top: current.last)
        switch at {
        case .chat(let p): FindInChat.shared.open(Streams.chat(p))
        case .thread(let id): FindInChat.shared.open(Streams.thread(id))
        default: break
        }
    }
}

extension Said {
    /// The messages of a feed as find and Up read them; `plain` drops the Markdown, so links and marks never match.
    @MainActor
    static func of(_ items: [Item], plain: Bool) -> [Said] {
        let gone = MessageActions.shared.deleted.union(MessageActions.shared.deleting)
        return items.compactMap { it -> Said? in
            guard it.marks?.deleted != true, !gone.contains(it.itemId) else { return nil }
            let words: (String) -> String = { plain ? Prose.plain($0) : $0 }
            switch it {
            case .message(let id, _, let author, _, let text, _, _, _, _, _, _, _, _):
                return Said(id: id, text: words(text), mine: author == "human")
            case .you(let id, _, let text, _, let author, _, _):
                return Said(id: id, text: words(text), mine: author != "coordinator")
            case .agent(let id, _, let text, _):
                return Said(id: id, text: words(text), mine: false)
            default:
                return nil
            }
        }
    }
}

extension MessageRef {
    /// Your last message in a chat or a thread, for Up in its empty composer.
    @MainActor
    static func lastMine(_ client: Client, stream: String) -> MessageRef? {
        let items: [Item]
        let project: String
        switch FindInChat.column(stream) {
        case .chat(let p):
            items = client.chat(p).items
            project = p
        case .thread(let id):
            let tv = client.thread(id)
            items = tv.items
            project = tv.thread?.project ?? ""
        default:
            return nil
        }
        guard let m = ComposerKey.lastMine(Said.of(items, plain: false)) else { return nil }
        return MessageRef(stream: stream, id: m.id, text: m.text, mine: true, author: "You", project: project)
    }
}

/// The find bar at the top of a chat or a thread (prototype "Find in chat"): the field, "3 of 12", previous and next,
/// Done. Return or Command G goes to the next match, Shift Return or Command Shift G to the previous one; Escape or Done
/// closes it and the feed stays where it is.
struct FindBar: View {
    let stream: String
    let items: [Item]
    let proxy: ScrollViewProxy
    @FocusState private var focused: Bool

    var body: some View {
        let f = FindInChat.shared
        if f.stream == stream {
            @Bindable var f = f
            let said = Said.of(items, plain: true)
            HStack(spacing: 8) {
                Image(systemName: "magnifyingglass").font(.scaled(size: 14, weight: .medium)).foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
                TextField("Find", text: $f.text)
                    .textFieldStyle(.plain)
                    .font(Theme.F.body)
                    .focused($focused)
                    .onSubmit { f.finder.next() }
                    .onKeyPress(.return, phases: .down) { press in
                        if press.modifiers.contains(.shift) { f.finder.previous() } else { f.finder.next() }
                        return .handled
                    }
                    .onKeyPress(.escape) {
                        f.close()
                        return .handled
                    }
                    #if os(macOS)
                        .onExitCommand { f.close() }
                    #endif
                    .accessibilityIdentifier("find-field")
                Text(f.finder.count)
                    .font(Theme.F.footnote)
                    .monospacedDigit()
                    .foregroundStyle(Theme.text3)
                    .lineLimit(1)
                    .accessibilityIdentifier("find-count")
                circle("chevron.up", label: "Previous", id: "find-previous") { f.finder.previous() }
                circle("chevron.down", label: "Next", id: "find-next") { f.finder.next() }
                Button("Done") { f.close() }
                    .font(Theme.F.footnote.weight(.semibold))
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 10)
                    .frame(height: 26)
                    .background(Capsule().fill(Theme.fill3))
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("find-done")
            }
            .padding(.leading, 12)
            .padding(.trailing, 8)
            .frame(height: 38)
            .glassEffect(Theme.glass, in: .capsule)
            .frame(maxWidth: Theme.mac ? 640 : .infinity)
            .padding(.horizontal, Theme.mac ? 20 : 16)
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("find-bar")
            .onChange(of: f.text) { _, now in f.finder.search(now, in: said) }
            .onChange(of: said) { _, now in f.finder.update(now) }
            .onChange(of: f.finder.current) { _, id in if let id { show(id) } }
            .onChange(of: f.asks, initial: true) { _, _ in focused = true }
            .onDisappear { if f.stream == stream { f.close() } }
        }
    }

    /// The match in the middle of the column. The feed lays its rows out lazily, so a far jump can land near the row
    /// and a second, instant one puts it in place.
    private func show(_ id: String) {
        withAnimation(.snappy(duration: 0.25)) {
            proxy.scrollTo(id, anchor: .center)
        } completion: {
            proxy.scrollTo(id, anchor: .center)
        }
    }

    private func circle(_ symbol: String, label: String, id: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Image(systemName: symbol)
                .font(.scaled(size: 12, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(width: 26, height: 26)
                .background(Circle().fill(Theme.fill3))
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .disabled(FindInChat.shared.finder.current == nil)
        .accessibilityLabel(label)
        .accessibilityIdentifier(id)
    }
}

/// The found-message fill (prototype "A found message"): white at 13%, as a selected sidebar row, behind the row
/// Command F is on.
struct FoundFill: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        content.background {
            if on {
                RoundedRectangle(cornerRadius: 10, style: .continuous)
                    .fill(Theme.overlay(0.13))
                    .padding(.horizontal, -8)
                    .padding(.vertical, -4)
            }
        }
    }
}
