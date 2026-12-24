import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Tools: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav: Nav?
    let m: MessageRef
    let marks: MarksVm?
    let on: Bool
    let mine: Bool
    @State private var over = false
    @State private var overTools = false
    @State private var shown = false
    @State private var copied = false

    func body(content: Content) -> some View {
        if Kit.pointer, on, !m.text.isEmpty {
            content
                .onHover { over = $0 }
                .overlay(alignment: mine ? .topLeading : .topTrailing) {
                    if shown {
                        bar
                            .onHover { overTools = $0 }
                            .alignmentGuide(mine ? .leading : .trailing) { mine ? $0[.trailing] + 6 : $0[.leading] - 6 }
                            .transition(.opacity)
                    }
                }
                .task(id: over || overTools) {
                    let here = over || overTools
                    if !here { try? await Task.sleep(for: .milliseconds(140)) }
                    if !Task.isCancelled { withAnimation(.easeOut(duration: 0.12)) { shown = here } }
                }
        } else {
            content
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
        .padding(.top, 4)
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
