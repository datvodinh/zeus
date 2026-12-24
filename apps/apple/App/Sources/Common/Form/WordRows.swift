import DesignSystem
import SwiftUI

struct WordRows: View {
    @Environment(\.asForm) private var asForm
    let words: [String]
    let prompt: String
    let ids: (word: String, add: String)
    let add: (String) async -> Bool
    let remove: (String) -> Void
    @State private var text = ""
    @State private var tried = ""
    @FocusState private var typing: Bool

    var body: some View {
        ForEach(words, id: \.self) { word in
            HStack(spacing: Kit.now.gap) {
                Text(verbatim: word)
                    .words(.code)
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .truncationMode(.middle)
                    .frame(maxWidth: asForm ? nil : .infinity, alignment: .leading)
                RoundButton("xmark", label: "Remove \(word)", size: Kit.pick(32, pad: 32, mac: 24)) { remove(word) }
                    .padding(.trailing, Kit.pick(-8, pad: -8, mac: -6))
                    .padding(.vertical, -4)
            }
            .row()
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier(ids.word)
        }
        TextField(prompt, text: $text, prompt: Text(prompt).foregroundStyle(Theme.text3))
            .textFieldStyle(.plain)
            .font(.role(.code))
            .foregroundStyle(Theme.text)
            .tint(Theme.accent)
            .autocorrectionDisabled()
            .submitLabel(.done)
            .focused($typing)
            .onSubmit { Task { await enter() } }
            .onChange(of: typing) { _, on in if !on, trimmed != tried { Task { await enter() } } }
            .modifier(WordField(asForm: asForm))
            .row()
            .onTapGesture { typing = true }
            .accessibilityAddTraits(.isButton)
            .accessibilityLabel(prompt)
            .accessibilityIdentifier(ids.add)
    }

    private struct WordField: ViewModifier {
        let asForm: Bool

        func body(content: Content) -> some View {
            if asForm { content.formField().frame(maxWidth: 240) } else { content }
        }
    }

    private var trimmed: String { text.trimmingCharacters(in: .whitespacesAndNewlines) }

    private func enter() async {
        let word = trimmed
        tried = word
        guard !word.isEmpty, await add(word) else { return }
        text = ""
        tried = ""
    }
}
