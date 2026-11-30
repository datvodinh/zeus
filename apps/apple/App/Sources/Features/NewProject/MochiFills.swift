import Components
import DesignSystem
import SwiftUI

/// The three circles a Mochi sits on, each with the chosen bust; the chosen one has a ring.
struct MochiFills: View {
    let look: String
    @Binding var tone: String

    var body: some View {
        HStack(spacing: Theme.mac ? 25 - 17 : 8) {
            ForEach(["1", "2", "3"], id: \.self) { t in
                Button {
                    tone = t
                } label: {
                    MochiBust(look: look, tone: t, size: Theme.mac ? 40 : 44)
                        .padding(6.5)
                        .overlay(Circle().inset(by: 1.25).stroke(Theme.text, lineWidth: tone == t ? 2.5 : 0))
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Fill \(t)")
                .accessibilityValue(ProjectLook.avatarLooks.first { $0.key == look }?.name ?? "")
                .accessibilityAddTraits(tone == t ? .isSelected : [])
                .accessibilityIdentifier("mascot-fill-\(t)")
            }
        }
        .opacity(look.isEmpty ? 0 : 1)
        #if os(iOS)
            .sensoryFeedback(.selection, trigger: tone)
        #endif
    }
}
