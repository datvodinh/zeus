import SwiftUI
import Tokens

@MainActor
extension Animation {
    private static let pace = Kit.pointer ? 0.75 : 1.0
    public static let slow = Double(ProcessInfo.processInfo.environment["E2E_SLOW"] ?? "1") ?? 1
    public static let kind = Int(ProcessInfo.processInfo.environment["E2E_PANE"] ?? "0") ?? 0

    public static var travel: Animation { moves(Tokens.nativeMotionTravel, bounce: 0.12) }
    public static var settle: Animation { moves(Tokens.nativeMotionSettle, bounce: 0) }
    public static var snap: Animation { moves(Tokens.nativeMotionSnap, bounce: 0.3) }
    public static var fade: Animation { .easeOut(duration: Tokens.nativeMotionFade * slow) }
    public static var keyboard: Animation { .interpolatingSpring(mass: 3, stiffness: 1000, damping: 500, initialVelocity: 0) }

    private static func moves(_ seconds: Double, bounce: Double) -> Animation {
        still ? .linear(duration: 0) : .spring(duration: seconds * pace * slow, bounce: bounce)
    }

    #if os(macOS)
        private static var still: Bool { NSWorkspace.shared.accessibilityDisplayShouldReduceMotion }
    #else
        private static var still: Bool { UIAccessibility.isReduceMotionEnabled }
    #endif
}
