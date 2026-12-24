import DesignSystem
import SwiftUI

struct AnswerField: View {
    let placeholder: String
    @Binding var text: String
    var id = "answer"
    var focuses = false
    var off = false
    let send: (String) -> Void
    @State private var dictation = Dictation()
    @FocusState private var focused: Bool

    var body: some View {
        let role = Kit.pick(Role.chat, pad: .body, mac: .body)
        let high: CGFloat = Kit.pick(44, pad: 40, mac: 28)
        HStack(alignment: .bottom, spacing: 0) {
            WordsField(label: placeholder, text: dictation.on ? .constant(dictation.joined(text)) : $text, role: role, id: id, send: submit)
                .focused($focused)
                .disabled(dictation.on)
                .padding(.vertical, WordsField.side(role, in: high))
                .padding(.leading, Kit.pick(14, pad: 16, mac: 14))
                .padding(.trailing, 6)
            Ends(
                dictation: dictation, full: dictation.on || !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty, busy: false, off: off, small: true, hear: hear,
                send: submit
            )
            .padding(.bottom, Kit.pointer ? 2 : 0)
        }
        .padding(Kit.pointer ? EdgeInsets(top: 0, leading: 0, bottom: 0, trailing: 2) : EdgeInsets(top: 2, leading: 2, bottom: 2, trailing: 2))
        .background(Theme.well, in: Theme.rounded(Kit.pick(24, pad: 22, mac: 14)))
        .tapTypes($focused)
        .accessibilityElement(children: .contain)
        .onAppear { if focuses { focused = true } }
        .onDisappear { if dictation.on { dictation.cancel() } }
    }

    private func hear() {
        if dictation.on { text = dictation.ends(text) } else { Task { await dictation.start() } }
    }

    private func submit() {
        if dictation.on { text = dictation.ends(text) }
        let said = text.trimmingCharacters(in: .whitespacesAndNewlines)
        if !said.isEmpty, !off { send(said) }
    }
}
