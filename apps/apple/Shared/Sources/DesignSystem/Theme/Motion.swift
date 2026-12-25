import SwiftUI
import Tokens

@MainActor
extension Animation {
    private static let pace = Kit.pointer ? 0.75 : 1.0

    public static var travel: Animation { moves(Tokens.nativeMotionTravel, bounce: 0.12) }
    public static var settle: Animation { moves(Tokens.nativeMotionSettle, bounce: 0) }
    public static var snap: Animation { moves(Tokens.nativeMotionSnap, bounce: 0.3) }
    public static var fade: Animation { .easeOut(duration: Tokens.nativeMotionFade) }
    public static var keyboard: Animation { .spring(duration: 0.344, bounce: 0) }

    private static func moves(_ seconds: Double, bounce: Double) -> Animation {
        still ? .linear(duration: 0) : .spring(duration: seconds * pace, bounce: bounce)
    }

    #if os(macOS)
        private static var still: Bool { NSWorkspace.shared.accessibilityDisplayShouldReduceMotion }
    #else
        private static var still: Bool { UIAccessibility.isReduceMotionEnabled }
    #endif
}

@MainActor
extension AnyTransition {
    public static func part(deeper: Bool) -> AnyTransition {
        .asymmetric(insertion: .offset(x: deeper ? 24 : -24).combined(with: .opacity), removal: .opacity)
    }
}
