import Components
import DesignSystem
import Mochi
import SwiftUI

struct LookButton: View {
    let look: Look
    var mood: Mood?
    let size: CGFloat
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Face(look, mood: mood, size: size, seat: .whole).contentShape(.rect)
        }
        .buttonStyle(.press)
        .accessibilityLabel("Appearance")
        .accessibilityIdentifier("project-look")
    }
}
