import DesignSystem
import SwiftUI

struct SavedTitle: View {
    let label: String
    let value: String
    var role = Role.title
    var id = ""
    let save: (String) -> Void
    @State private var text = ""
    @FocusState private var typing: Bool

    var body: some View {
        TextField(label, text: $text, prompt: Text(label).foregroundStyle(Theme.text3))
            .textFieldStyle(.plain)
            .font(.role(role))
            .foregroundStyle(Theme.text)
            .tint(Theme.accent)
            .multilineTextAlignment(.center)
            .submitLabel(.done)
            .focused($typing)
            .onSubmit { typing = false }
            .modifier(Keeps(text: $text, value: value, typing: typing, needed: true, save: save))
            .accessibilityLabel(label)
            .accessibilityIdentifier(id)
    }
}

struct SavedWords: View {
    let label: String
    let value: String
    var needed = false
    var lines = 3...12
    var mono = false
    var id = ""
    let save: (String) -> Void
    @State private var text = ""
    @FocusState private var typing: Bool

    var body: some View {
        TextField(label, text: $text, prompt: Text(label).foregroundStyle(Theme.text3), axis: .vertical)
            .lineLimit(lines)
            .font(.role(mono ? .code : .body))
            .field(lines: true)
            .focused($typing)
            .tapTypes($typing)
            .modifier(Keeps(text: $text, value: value, typing: typing, needed: needed, save: save))
            .accessibilityLabel(label)
            .accessibilityIdentifier(id)
    }
}

struct SavedRow: View {
    let label: String
    let value: String
    var prompt = ""
    var needed = false
    var most: Int?
    var id = ""
    let save: (String) -> Void
    @State private var text = ""
    @FocusState private var typing: Bool

    var body: some View {
        InputRow(label: label, text: $text, prompt: prompt, id: id)
            .focused($typing)
            .submitLabel(.done)
            .onSubmit { typing = false }
            .onChange(of: text) { _, now in if let most, now.count > most { text = String(now.prefix(most)) } }
            .modifier(Keeps(text: $text, value: value, typing: typing, needed: needed, save: save))
    }
}

private struct Keeps: ViewModifier {
    @Binding var text: String
    let value: String
    let typing: Bool
    let needed: Bool
    let save: (String) -> Void

    func body(content: Content) -> some View {
        content
            .onChange(of: value, initial: true) { _, now in if !typing { text = now } }
            .onChange(of: typing) { _, on in if !on { leave() } }
            .onDisappear { if typing { leave() } }
    }

    private func leave() {
        let next = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard next != value.trimmingCharacters(in: .whitespacesAndNewlines) else { return }
        if needed, next.isEmpty { text = value } else { save(next) }
    }
}
