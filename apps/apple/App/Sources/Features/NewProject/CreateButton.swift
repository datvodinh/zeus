import DesignSystem
import SwiftUI

/// Create: the same size while it works, with a spinner in place of the word.
struct CreateButton: View {
    let draft: ProjectDraft
    let create: () -> Void

    var body: some View {
        Button(action: create) {
            ZStack {
                Text("Create").opacity(draft.busy ? 0 : 1)
                if draft.busy { Spinner(size: 18, line: 2) }
            }
            #if os(macOS)
                .font(.mac(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(maxWidth: .infinity)
                .frame(height: 45)
                .contentShape(Capsule())
            #endif
        }
        #if os(macOS)
            .buttonStyle(.plain)
            .glassEffect(.regular.tint(Color.white.opacity(0.17)).interactive(), in: .capsule)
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
