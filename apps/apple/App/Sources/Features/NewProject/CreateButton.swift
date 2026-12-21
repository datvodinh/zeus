import DesignSystem
import SwiftUI

/// Create, the sheet's main button: the same size while it works, with a spinner in place of the word.
struct CreateButton: View {
    let draft: ProjectDraft
    let create: () -> Void

    var body: some View {
        Button(action: create) {
            ZStack {
                Text("Create").opacity(draft.busy ? 0 : 1)
                if draft.busy { Dots(size: 6, ink: Theme.onAccent) }
            }
            #if os(macOS)
                .font(.mac(size: DeskLook.text, weight: .semibold))
                .foregroundStyle(Theme.onAccent)
                .padding(.horizontal, 18)
                .frame(minWidth: 88)
                .frame(height: DeskLook.button)
                .background(Capsule().fill(Theme.accent))
                .contentShape(Capsule())
            #endif
        }
        #if os(macOS)
            .buttonStyle(.plain)
            .opacity(draft.ready ? 1 : 0.4)
        #else
            .buttonStyle(.pillPrimaryLarge)
        #endif
        .disabled(!draft.ready)
        .allowsHitTesting(!draft.busy)
        .accessibilityLabel(draft.busy ? "Creating" : "Create")
        .accessibilityIdentifier("create-project")
    }
}
