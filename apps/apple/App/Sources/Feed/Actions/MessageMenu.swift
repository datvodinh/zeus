import ClientKit
import CoreFFI
import SwiftUI

struct ReactionItems: View {
    let m: MessageRef
    let marks: MarksVm?
    let model: AppModel

    var body: some View {
        ForEach(MessageActions.reactions, id: \.self) { emoji in
            let given = marks?.given(emoji) ?? false
            Button {
                MessageActions.shared.react(m, emoji, on: !given, model: model)
            } label: {
                Text(verbatim: emoji)
            }
            .menuActionDismissBehavior(.enabled)
        }
    }
}

struct MessageMenu: View {
    let m: MessageRef
    let marks: MarksVm?
    let model: AppModel
    let nav: Nav?

    var body: some View {
        let actions = MessageActions.shared
        ControlGroup { ReactionItems(m: m, marks: marks, model: model) }.controlGroupStyle(.palette)
        Button("Reply") {
            actions.reply(m)
            nav?.focusComposer += 1
        }
        .accessibilityIdentifier("message-reply")
        Button("Copy") {
            Clipboard.copy(Plain.words(m.text))
            model.show("Copied")
        }
        .accessibilityIdentifier("message-copy")
        if m.mine {
            Button("Edit") {
                actions.edit(m)
                nav?.focusComposer += 1
            }
            .accessibilityIdentifier("message-edit")
        }
        Button("Forward\u{2026}") { actions.forwarding = m }.accessibilityIdentifier("message-forward")
        Divider()
        Button("Delete", role: .destructive) { actions.delete(m, model: model) }.accessibilityIdentifier("message-delete")
    }
}

struct ForwardHost: ViewModifier {
    func body(content: Content) -> some View {
        let actions = MessageActions.shared
        content.sheet(item: Binding(get: { actions.forwarding }, set: { actions.forwarding = $0 })) { ForwardSheet(m: $0) }
    }
}
