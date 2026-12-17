import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

/// A thread's icon wherever it is named (design system 68): a message bubble on a disc in the color of the thread's
/// state, 20 in a pill and a capsule, 16 in a label and a status line. The one place the apps say a state with a
/// hue, so a word always goes with it, and with Differentiate Without Color on the bubble is the state's own shape.
struct ThreadIcon: View {
    let look: ThreadLook
    /// A turn is running.
    var live = false
    var size: CGFloat = ThreadIcon.pill
    /// On the accent (a card that needs you): the disc is the accent's ink and the bubble the accent.
    var inverted = false
    @Environment(\.accessibilityReduceMotion) private var still
    @Environment(\.accessibilityDifferentiateWithoutColor) private var shapes

    static var pill: CGFloat { Theme.mac ? 18 : 20 }
    static var label: CGFloat { Theme.mac ? 14 : 16 }

    var body: some View {
        Circle().fill(inverted ? Theme.onAccent : look.color)
            .frame(width: size, height: size)
            .overlay {
                Image(systemName: shapes ? look.shape : ThreadIcon.glyph)
                    .font(.system(size: size * (shapes ? 0.5 : 0.48), weight: .bold))
                    .foregroundStyle(inverted ? Theme.accent : Theme.onAccent)
            }
            // The pulse is the disc's own: an animation started from onAppear would carry the page's layout along.
            .phaseAnimator(live && !still ? [1.0, 0.45] : [1.0]) { disc, glow in
                disc.opacity(glow)
            } animation: { _ in
                .easeInOut(duration: 0.8)
            }
            .accessibilityHidden(true)
    }

    static let glyph = "bubble.left.fill"
}

extension ThreadLook {
    var color: Color {
        switch self {
        case .working: Theme.threadWorking
        case .needs: Theme.accent
        case .done: Theme.threadDone
        case .failed: Theme.danger
        case .idle: Theme.threadIdle
        }
    }

    /// The state's own shape, for a person who has asked not to be told things by color alone.
    var shape: String {
        switch self {
        case .working: "circle.fill"
        case .needs: "square.fill"
        case .done: "checkmark"
        case .failed: "xmark"
        case .idle: "pause.fill"
        }
    }
}

extension ThreadVm {
    var look: ThreadLook { ThreadLook(state: state, rested: rested) }
}
