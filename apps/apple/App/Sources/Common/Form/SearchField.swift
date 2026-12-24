import DesignSystem
import SwiftUI

struct SearchField: View {
    @Binding var text: String
    var prompt = "Search"
    var id = ""
    @Environment(\.ground) private var ground

    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: "magnifyingglass")
                .font(.system(size: Kit.pick(16, pad: 16, mac: 12), weight: .semibold))
                .foregroundStyle(Theme.text3)
                .accessibilityHidden(true)
            TextField(prompt, text: $text, prompt: Text(prompt).foregroundStyle(Theme.text3))
                .textFieldStyle(.plain)
                .font(.role(.body))
                .foregroundStyle(Theme.text)
                .tint(Theme.accent)
                .autocorrectionDisabled()
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                #endif
                .accessibilityLabel(prompt)
                .accessibilityIdentifier(id)
            if !text.isEmpty {
                Button {
                    text = ""
                } label: {
                    Image(systemName: "xmark.circle.fill").foregroundStyle(Theme.text3)
                }
                .buttonStyle(.press)
                .accessibilityLabel("Clear")
            }
        }
        .padding(.horizontal, Kit.pick(16, pad: 16, mac: 12))
        .frame(height: Kit.pick(44, pad: 44, mac: 32))
        .background(ground == .page ? Theme.bg2 : Theme.fillPane, in: .capsule)
    }
}
