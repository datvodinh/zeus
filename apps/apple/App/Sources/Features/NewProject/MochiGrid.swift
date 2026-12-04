#if os(macOS)
    import Components
    import DesignSystem
    import SwiftUI

    /// The Mac's Mochis (mac-spec, New Project): all twelve, six across, with a ring on the chosen one.
    struct MochiGrid: View {
        @Binding var look: String
        let tone: String

        var body: some View {
            LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 0), count: 6), spacing: 16) {
                ForEach(ProjectLook.avatarLooks, id: \.key) { l in
                    Button {
                        look = l.key
                    } label: {
                        MochiBust(look: l.key, tone: tone, size: 65)
                            .overlay(Circle().stroke(Theme.text, lineWidth: look == l.key ? 2.5 : 0).padding(-5.25))
                            .contentShape(Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(l.name)
                    .accessibilityAddTraits(look == l.key ? .isSelected : [])
                    .accessibilityIdentifier("mascot-\(l.key)")
                }
            }
        }
    }
#endif
