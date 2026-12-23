import SwiftUI
import Tokens

extension Animation {
    private static let pace = Kit.pointer ? 0.75 : 1.0

    public static var travel: Animation { .spring(duration: Tokens.nativeMotionTravel * pace, bounce: 0.12) }
    public static var settle: Animation { .spring(duration: Tokens.nativeMotionSettle * pace, bounce: 0) }
    public static var snap: Animation { .spring(duration: Tokens.nativeMotionSnap * pace, bounce: 0.3) }
    public static var fade: Animation { .easeOut(duration: Tokens.nativeMotionFade) }
    public static var keyboard: Animation { .interpolatingSpring(mass: 3, stiffness: 1000, damping: 500, initialVelocity: 0) }
}
