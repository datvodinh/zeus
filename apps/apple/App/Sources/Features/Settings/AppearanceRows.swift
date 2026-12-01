import DesignSystem
import SwiftUI
import Tokens

/// Account > Appearance (design system 57): the mode in the system's segmented control, then five accent swatches.
/// Both apply at once to the whole app and are kept on this device only, like Text size. No names on screen:
/// VoiceOver reads them, and the Mac shows them as a tooltip.
struct AppearanceRows: View {
    @State private var look = Appearance.shared

    var body: some View {
        VStack(spacing: 0) {
            FormSegments(
                id: "appearance-mode",
                options: AppearanceMode.allCases.map { (value: $0.rawValue, label: $0.name) },
                selection: Binding(get: { look.mode.rawValue }, set: { look.mode = AppearanceMode(rawValue: $0) ?? .system })
            )
            .padding(.horizontal, 16)
            .frame(minHeight: Theme.S.cellHeight)
            Sep()
            HStack(spacing: 0) {
                ForEach(AccentChoice.allCases, id: \.self) { choice in
                    swatch(choice)
                }
            }
            .padding(.horizontal, 16)
            .frame(height: 64)
        }
        .sensoryFeedback(.selection, trigger: look.mode)
        .sensoryFeedback(.selection, trigger: look.accent)
    }

    /// A 32 circle in a 44 target. The ring is drawn for every swatch and only its opacity changes, so nothing moves.
    private func swatch(_ choice: AccentChoice) -> some View {
        let on = look.accent == choice
        return Button {
            withAnimation(.easeInOut(duration: 0.2)) { look.accent = choice }
        } label: {
            Circle().fill(choice.fill)
                .frame(width: 32, height: 32)
                .overlay(Circle().strokeBorder(Theme.text, lineWidth: 2.5).frame(width: 45, height: 45).opacity(on ? 1 : 0))
                .frame(width: 44, height: 44)
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .frame(maxWidth: .infinity)
        .help(choice.name)
        .accessibilityLabel("\(choice.name), accent color")
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("accent-\(choice.rawValue)")
    }
}
