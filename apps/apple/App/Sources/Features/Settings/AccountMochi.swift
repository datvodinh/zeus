import Components
import DesignSystem
import SwiftUI

/// Your own Mochi: the look you picked in Account, kept on this device like the mode and the accent.
struct AccountMochi: View {
    @AppStorage("account-mochi") private var look = "classic"
    var size: CGFloat = 32

    var body: some View {
        MochiBust(look: ProjectLook.avatarLooks.contains { $0.key == look } ? look : "classic", tone: "2", size: size)
    }
}

/// Account > Change Mochi: the twelve looks, four across, a ring on yours. A tap picks and closes.
struct AccountMochiSheet: View {
    @Environment(\.dismiss) private var dismiss
    @AppStorage("account-mochi") private var look = "classic"

    var body: some View {
        NavigationStack {
            ScrollView {
                LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 0), count: 4), spacing: 18) {
                    ForEach(ProjectLook.avatarLooks, id: \.key) { l in
                        Button {
                            look = l.key
                            dismiss()
                        } label: {
                            MochiBust(look: l.key, tone: "2", size: CGFloat(64).grown)
                                .overlay(Circle().stroke(Theme.text, lineWidth: 2.5).padding(-5).opacity(look == l.key ? 1 : 0))
                                .frame(maxWidth: .infinity)
                                .contentShape(Circle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel(l.name)
                        .accessibilityAddTraits(look == l.key ? .isSelected : [])
                        .accessibilityIdentifier("account-mochi-\(l.key)")
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 12)
            }
            .navigationTitle("Your Mochi")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .confirmationAction) { Button("Done") { dismiss() }.accessibilityIdentifier("account-mochi-done") }
            }
        }
        .presentationDetents([.medium])
        .sheetStyle()
        .sensoryFeedback(.selection, trigger: look)
    }
}
