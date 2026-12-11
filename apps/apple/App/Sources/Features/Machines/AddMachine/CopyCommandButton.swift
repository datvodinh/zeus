import ClientKit
import DesignSystem
import SwiftUI

/// Copy Command, then "✓ Copied" for 1.5 s at the same width.
struct CopyCommandButton: View {
    @Environment(AppModel.self) private var model
    let pair: PairCode

    var body: some View {
        Button {
            pair.copy(model)
        } label: {
            HStack(spacing: 6) {
                if pair.copied { Image(systemName: "checkmark").accessibilityHidden(true) }
                Text(pair.copied ? "Copied" : "Copy Command")
            }
            .contentTransition(.opacity)
        }
        .buttonStyle(.pillPrimaryLarge)
        .disabled(pair.command.isEmpty)
        .animation(.easeOut(duration: 0.15), value: pair.copied)
        .accessibilityIdentifier("copy-command")
    }
}
