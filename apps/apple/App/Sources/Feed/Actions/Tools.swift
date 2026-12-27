import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Tools: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav: Nav?
    @Environment(\.feedStand) private var stand
    @Environment(\.slim) private var slim
    let m: MessageRef
    let marks: MarksVm?
    let on: Bool
    let at: Hangs.Corner
    @State private var pointed = Pointed()
    @State private var copied = false

    func body(content: Content) -> some View {
        if Kit.pointer, !m.text.isEmpty {
            content
                .environment(\.selects, pointed.met)
                .onHover { pointed.row($0, in: stand) }
                .overlay(alignment: at == .card && !slim ? .topTrailing : .topLeading) {
                    if on, pointed.shown { stands.transition(.opacity) }
                }
                #if os(macOS)
                    .onAppear { pointed.stays(true) }
                    .onDisappear { pointed.stays(false) }
                #endif
        } else {
            content
        }
    }

    /// Beside the message, or over the corner of one that can fill the page.
    @ViewBuilder private var stands: some View {
        let bar = bar.onHover { pointed.tools($0, in: stand) }
        switch at {
        case .mine: bar.padding(.trailing, 6).frame(width: 0, alignment: .trailing).offset(y: 4)
        case .card where !slim: bar.padding(.leading, 6).frame(width: 0, alignment: .leading).offset(y: 4)
        default:
            bar.padding(.trailing, 8)
                .frame(minWidth: 116, maxWidth: .infinity, alignment: .trailing)
                .offset(y: at == .plain ? -28 : -24)
        }
    }

    private var bar: some View {
        HStack(spacing: 0) {
            menu("face.smiling", "React", "hover-react") { ReactionItems(m: m, marks: marks, model: model) }
            tool("arrowshape.turn.up.left", "Reply", "hover-reply") {
                MessageActions.shared.reply(m)
                nav?.focusComposer += 1
            }
            tool(copied ? "checkmark" : "square.on.square", copied ? "Copied" : "Copy", "hover-copy") {
                Clipboard.copy(Plain.words(m.text))
                copied = true
            }
            .modifier(CopiedFades(copied: $copied))
            menu("ellipsis", "More", "hover-more") { MessageMenu(m: m, marks: marks, model: model, nav: nav) }
        }
        .padding(2)
        .glassEffect(.regular, in: .capsule)
        .fixedSize()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("message-actions")
    }

    private func tool(_ icon: String, _ label: String, _ id: String, _ run: @escaping () -> Void) -> some View {
        RoundButton(icon, label: label, size: 26, action: run).accessibilityIdentifier(id)
    }

    private func menu<Items: View>(_ icon: String, _ label: String, _ id: String, @ViewBuilder _ items: () -> Items) -> some View {
        Menu(content: items) {
            Image(systemName: icon)
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(Theme.text2)
                .frame(width: 26, height: 26)
                .contentShape(Circle())
        }
        .menuStyle(.button)
        .buttonStyle(.press)
        .menuIndicator(.hidden)
        .help(label)
        .accessibilityLabel(label)
        .accessibilityIdentifier(id)
    }
}
