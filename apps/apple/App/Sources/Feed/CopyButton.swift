import DesignSystem
import SwiftUI

/// Copy, beside a block of code or a command: it says Copied for a second and a half, at the same width.
struct CopyButton: View {
    let text: String
    @State private var copied = false

    var body: some View {
        Button {
            Clipboard.copy(text)
            copied = true
        } label: {
            Text(copied ? "Copied" : "Copy")
                .font(.scaled(size: 15, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(minWidth: 56, alignment: .trailing)
                .padding(.vertical, 6)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .padding(.vertical, -6)
        .task(id: copied) {
            guard copied else { return }
            try? await Task.sleep(for: .seconds(1.5))
            copied = false
        }
        .accessibilityIdentifier("copy")
    }
}
