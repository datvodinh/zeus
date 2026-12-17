import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

/// A thread's icon wherever it is named (design system 68): the message icon alone, with no disc and no hue (Dat,
/// 2026-12-17: "just icon", "no color", "just theme color"). The words beside it say the state. It is 20 in a pill
/// and a capsule, in the text's color, and 16 and quieter in a label and a status line.
struct ThreadIcon: View {
    /// A turn is running: the icon pulses.
    var live = false
    var size: CGFloat = Self.pill
    /// On the accent (a card that needs you): the icon is the accent's ink.
    var inverted = false
    /// Beside words that are not the usual color for its size.
    var ink: Color?
    @Environment(\.accessibilityReduceMotion) private var still

    static var pill: CGFloat { Theme.mac ? 18 : 20 }
    static var label: CGFloat { Theme.mac ? 14 : 16 }
    static let glyph = "bubble.left"

    private var color: Color { ink ?? (inverted ? Theme.onAccent : size < Self.pill ? Theme.text2 : Theme.text) }

    private var symbol: some View {
        Image(systemName: Self.glyph)
            .font(.system(size: size * 0.78, weight: .semibold))
            .foregroundStyle(color)
            .frame(width: size, height: size)
    }

    var body: some View {
        let kind = PerfVariant.shared.kind
        let big = size >= Self.pill
        let pulses = kind == 1 || (kind == 2 && big) || (kind == 3 && !big)
        let phases: [Double] = live && !still && pulses ? [1.0, 0.45] : [1.0]
        symbol
            .phaseAnimator(phases) { icon, glow in
                icon.opacity(glow)
            } animation: { _ in
                .easeInOut(duration: 0.8)
            }
            .id(kind)
            .accessibilityHidden(true)
    }
}

extension ThreadVm {
    var look: ThreadLook { ThreadLook(state: state, rested: rested) }
}
