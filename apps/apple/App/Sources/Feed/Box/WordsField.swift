import DesignSystem
import SwiftUI

struct WordsField: View {
    let label: String
    @Binding var text: String
    var role = Role.chat
    var most = 6
    var id = ""
    let send: () -> Void

    var body: some View {
        TextField(label, text: $text, prompt: Text(label).foregroundStyle(Theme.text3), axis: .vertical)
            .textFieldStyle(.plain)
            .font(.role(role))
            .lineSpacing(role.leading)
            .foregroundStyle(Theme.text)
            .tint(Theme.accent)
            .lineLimit(1...most)
            .onSubmit(send)
            #if os(macOS)
                .onKeyPress(.return, phases: .down) { press in
                    if press.modifiers.contains(.shift) { return .ignored }
                    send()
                    return .handled
                }
            #endif
            .accessibilityIdentifier(id)
    }

    static func side(_ role: Role, in height: CGFloat) -> CGFloat { max(0, (height - role.size * 1.1934) / 2) }
}
