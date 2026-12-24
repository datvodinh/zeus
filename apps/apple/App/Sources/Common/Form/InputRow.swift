import DesignSystem
import SwiftUI

struct InputRow: View {
    let label: String
    @Binding var text: String
    var prompt = ""
    var secret = false
    var mono = false
    var id = ""

    var body: some View {
        HStack(spacing: Kit.pick(12, pad: 12, mac: 10)) {
            Text(label).words(.body).foregroundStyle(Theme.text).fixedSize()
            Group {
                if secret {
                    SecureField(label, text: $text, prompt: Text(prompt).foregroundStyle(Theme.text3))
                } else {
                    TextField(label, text: $text, prompt: Text(prompt).foregroundStyle(Theme.text3))
                }
            }
            .textFieldStyle(.plain)
            .font(.role(mono ? .code : .body))
            .foregroundStyle(Theme.text)
            .tint(Theme.accent)
            .multilineTextAlignment(.trailing)
            .autocorrectionDisabled()
            .accessibilityLabel(label)
            .accessibilityIdentifier(id)
        }
        .row()
    }
}
