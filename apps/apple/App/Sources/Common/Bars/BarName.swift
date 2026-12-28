import Components
import DesignSystem
import Mochi
import SwiftUI

struct BarName {
    var name: String
    var look: Look?
    var mood: Mood?
    var extra = ""
    var says = ""
    var label = ""
    var id = "title"
    var plain = false
    var late = false
    var closes = false
    var project: String?
    var action: (() -> Void)?
    var back: (() -> Void)?
    var menu: AnyView?
    var field: AnyView?
    var beside: [AnyView] = []
    var choice: AnyView?
    /// Its page is a chat or a thread: the title stands over the words there, and the feed has the soft edge itself
    /// (`FeedScroll`).
    var feeds = false
    var width: CGFloat?
    var aside: CGFloat = 0

    static var face: CGFloat { Kit.pick(32, pad: 34, mac: 26) }
    var said: String { label.isEmpty ? name : label }
    var tells: String { [extra, says].filter { !$0.isEmpty }.joined(separator: ", ") }
}

struct CloseButton: View {
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Button {
            dismiss()
        } label: {
            Image(systemName: "xmark")
        }
        .accessibilityLabel("Close")
        .accessibilityIdentifier("page-close")
    }
}

struct NameField: View {
    let name: String
    let done: (String) -> Void
    @State private var text: String
    @State private var selection: TextSelection?
    @State private var left = false
    @FocusState private var focused: Bool

    init(name: String, done: @escaping (String) -> Void) {
        self.name = name
        self.done = done
        _text = State(initialValue: name)
    }

    var body: some View {
        TextField("Name", text: $text, selection: $selection)
            .textFieldStyle(.plain)
            .font(.role(.strong))
            .foregroundStyle(Theme.text)
            .tint(Theme.accent)
            .autocorrectionDisabled()
            .submitLabel(.done)
            .frame(minWidth: 96)
            .fixedSize()
            .focused($focused)
            .onAppear { focused = true }
            .onChange(of: focused) { _, on in if on { choose() } else { leave(text) } }
            .onSubmit { leave(text) }
            .onKeyPress(.escape) {
                leave(name)
                return .handled
            }
            .accessibilityIdentifier("name-field")
    }

    private func choose() {
        let dot = text.lastIndex(of: ".").flatMap { $0 > text.startIndex ? $0 : nil }
        selection = TextSelection(range: text.startIndex..<(dot ?? text.endIndex))
    }

    private func leave(_ to: String) {
        guard !left else { return }
        left = true
        let to = to.trimmingCharacters(in: .whitespacesAndNewlines)
        done(to.isEmpty ? name : to)
    }
}
