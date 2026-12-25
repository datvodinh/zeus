import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

@MainActor
@Observable
final class FindInChat {
    static let shared = FindInChat()
    private(set) var stream: String?
    var text = ""
    var finder = Finder()
    private(set) var asks = 0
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

    func found(in stream: String) -> String? { self.stream == stream ? finder.current : nil }

    static func column(_ stream: String) -> Route? {
        if stream.hasPrefix("chat:") { return .chat(String(stream.dropFirst("chat:".count))) }
        if stream.hasPrefix("thread:") { return .thread(String(stream.dropFirst("thread:".count))) }
        return nil
    }
}

extension Said {
    @MainActor
    static func of(_ items: [Item]) -> [Said] {
        items.compactMap { it -> Said? in
            guard it.marks?.deleted != true, !MessageActions.shared.isOut(it.itemId) else { return nil }
            switch it {
            case .message(let id, _, let author, _, let text, _, _, _, _, _, _, _, _):
                return Said(id: id, text: Plain.words(text), mine: author == "human")
            case .you(let id, _, let text, _, let author, _, _):
                return Said(id: id, text: Plain.words(text), mine: author != "coordinator")
            case .agent(let id, _, let text, _):
                return Said(id: id, text: Plain.words(text), mine: false)
            default:
                return nil
            }
        }
    }
}

extension Nav {
    func findInChat() {
        let at =
            desk
            ? FindPlace.desk(chat: tab == .projects && !archived ? lastProject : nil, pane: paneShown ? current.last : nil, typedIn: FindInChat.shared.typedIn)
            : FindPlace.phone(top: current.last)
        switch at {
        case .chat(let project): FindInChat.shared.open("chat:\(project)")
        case .thread(let id): FindInChat.shared.open("thread:\(id)")
        default: break
        }
    }
}

struct FindBar: View {
    @Environment(Client.self) private var client
    let stream: String
    let items: [Item]
    let proxy: ScrollViewProxy
    let stand: FeedStand
    @FocusState private var focused: Bool

    var body: some View {
        let find = FindInChat.shared
        if find.stream == stream {
            let said = Said.of(items)
            bar(find)
                .onChange(of: find.text) { _, now in find.finder.search(now, in: said) }
                .onChange(of: said) { _, now in find.finder.update(now) }
                .onChange(of: find.finder.current) { _, id in if let id { show(id) } }
                .onChange(of: find.asks, initial: true) { _, _ in focused = true }
                .onDisappear { if find.stream == stream { find.close() } }
                .transition(.offset(y: -14).combined(with: .opacity))
        }
    }

    private func bar(_ find: FindInChat) -> some View {
        @Bindable var find = find
        return HStack(spacing: Kit.pick(4, pad: 4, mac: 2)) {
            TextField("Find", text: $find.text, prompt: Text("Find").foregroundStyle(Theme.text3))
                .textFieldStyle(.plain)
                .font(.role(.body))
                .foregroundStyle(Theme.text)
                .focused($focused)
                .onKeyPress(.return, phases: .down) { press in
                    if press.modifiers.contains(.shift) { find.finder.previous() } else { find.finder.next() }
                    return .handled
                }
                .onSubmit { find.finder.next() }
                .onKeyPress(.escape) {
                    find.close()
                    return .handled
                }
                #if os(macOS)
                    .onExitCommand { find.close() }
                #endif
                .accessibilityIdentifier("find-field")
            Text(find.finder.count)
                .words(.small)
                .monospacedDigit()
                .foregroundStyle(Theme.text3)
                .lineLimit(1)
                .accessibilityIdentifier("find-count")
            step("chevron.up", "Previous", "find-previous") { find.finder.previous() }
            step("chevron.down", "Next", "find-next") { find.finder.next() }
            RoundButton("xmark", label: "Done", size: side) { find.close() }.accessibilityIdentifier("find-done")
        }
        .padding(.leading, Kit.pick(18, pad: 16, mac: 14))
        .padding(.trailing, Kit.pick(4, pad: 4, mac: 4))
        .frame(height: Kit.pick(44, pad: 44, mac: 36))
        .floats(in: .capsule)
        .frame(maxWidth: Kit.wide ? 480 : .infinity)
        .padding(.horizontal, 16)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("find-bar")
    }

    private var side: CGFloat { Kit.pick(36, pad: 36, mac: 28) }

    private func step(_ icon: String, _ label: String, _ id: String, _ action: @escaping () -> Void) -> some View {
        RoundButton(icon, label: label, size: side, action: action)
            .disabled(FindInChat.shared.finder.current == nil)
            .accessibilityIdentifier(id)
    }

    private func show(_ id: String) {
        let row = client.outbox.key(id)
        let far = stand.wants?(row) ?? false
        Task { @MainActor in
            if far { try? await Task.sleep(for: .milliseconds(40)) }
            withAnimation(.settle) {
                proxy.scrollTo(row, anchor: .center)
            } completion: {
                proxy.scrollTo(row, anchor: .center)
            }
        }
    }
}
