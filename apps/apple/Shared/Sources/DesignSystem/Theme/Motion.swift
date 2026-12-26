import SwiftUI
import Tokens

@MainActor
extension Spring {
    public static var settle: Spring { Spring(duration: Tokens.nativeMotionSettle * Animation.pace, bounce: 0) }
    /// A whole page that leaves, or one that comes in.
    public static var page: Spring { Spring(duration: 0.46, bounce: 0) }
}

@MainActor
extension Animation {
    fileprivate static let pace = Kit.pointer ? 0.75 : 1.0

    public static var travel: Animation { moves(Tokens.nativeMotionTravel, bounce: 0.12) }
    public static var settle: Animation { moves(Tokens.nativeMotionSettle, bounce: 0) }
    public static var snap: Animation { moves(Tokens.nativeMotionSnap, bounce: 0.3) }
    public static var fade: Animation { .easeOut(duration: Tokens.nativeMotionFade) }
    public static var keyboard: Animation { .spring(duration: 0.344, bounce: 0) }

    /// A movement that has been going for some time already: what shows up late is where it would be had it come in time.
    public static func going(_ spring: Spring, for seconds: Double = 0) -> Animation {
        still ? .linear(duration: 0) : seconds > 0 ? Animation(Going(spring: spring, since: seconds)) : .spring(spring)
    }

    private static func moves(_ seconds: Double, bounce: Double) -> Animation {
        still ? .linear(duration: 0) : .spring(duration: seconds * pace, bounce: bounce)
    }

    #if os(macOS)
        private static var still: Bool { NSWorkspace.shared.accessibilityDisplayShouldReduceMotion }
    #else
        private static var still: Bool { UIAccessibility.isReduceMotionEnabled }
    #endif
}

private struct Going: CustomAnimation {
    let spring: Spring
    let since: TimeInterval

    func animate<V: VectorArithmetic>(value: V, time: TimeInterval, context: inout AnimationContext<V>) -> V? {
        let at = since + time
        if at >= spring.duration { context.isLogicallyComplete = true }
        return at < spring.settlingDuration ? spring.value(target: value, time: at) : nil
    }
}

@MainActor
extension AnyTransition {
    /// One thing takes the place of another while the space around it changes: the old one is gone before they meet.
    public static var swap: AnyTransition {
        .asymmetric(insertion: .opacity.animation(.settle.delay(0.07)), removal: .opacity.animation(.easeOut(duration: 0.06)))
    }

    public static func part(deeper: Bool) -> AnyTransition {
        .asymmetric(insertion: .offset(x: deeper ? 24 : -24).combined(with: .opacity), removal: .opacity)
    }
}
