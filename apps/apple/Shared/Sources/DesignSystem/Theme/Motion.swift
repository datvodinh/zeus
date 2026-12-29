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
    /// A whole window that opens or closes, and a smaller change in it. Under Reduce Motion both only fade, so what uses them
    /// leaves out what travels.
    public static var opens: Animation { still ? .fade : .spring(duration: 0.62, bounce: 0) }
    public static var turns: Animation { still ? .fade : .settle }
    public static var fade: Animation { .easeOut(duration: Tokens.nativeMotionFade) }
    /// The page of another place of the desk shows through the one of before. Its time begins once the new page is drawn.
    public static var place: Animation { Animation(OnceDrawn(moves: .easeOut(duration: 0.2))) }
    /// What goes along with that: the mark in the strip, the edge of the list and the pane.
    public static var placeMoves: Animation? { still ? nil : place }
    public static var keyboard: Animation { .spring(duration: 0.344, bounce: 0) }

    /// The same movement, and over at one time for all that takes part in it. SwiftUI ends that of a short way sooner, and what
    /// has ended starts on the next one two frames after what goes on: things that belong together would part.
    public var inStep: Animation { Self.still ? self : Animation(InStep(moves: self, over: 1.5 * Tokens.nativeMotionTravel * Self.pace)) }

    /// A movement that has been going for some time already: what shows up late is where it would be had it come in time.
    public static func going(_ spring: Spring, for seconds: Double = 0) -> Animation {
        still ? .linear(duration: 0) : seconds > 0 ? Animation(Going(spring: spring, since: seconds)) : .spring(spring)
    }

    private static func moves(_ seconds: Double, bounce: Double) -> Animation {
        still ? .linear(duration: 0) : .spring(duration: seconds * pace, bounce: bounce)
    }

    /// Whether Reduce Motion is on, for what has no environment to read it from.
    #if os(macOS)
        public static var still: Bool { NSWorkspace.shared.accessibilityDisplayShouldReduceMotion }
    #else
        public static var still: Bool { UIAccessibility.isReduceMotionEnabled }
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

/// A page takes a moment to be built, and the first picture comes late by that. The time until then does not count, or a short
/// movement would be over before you saw any of it.
private struct OnceDrawn: CustomAnimation {
    private struct Clock: AnimationStateKey {
        static let defaultValue = Self()
        var last: TimeInterval = 0
        var late: TimeInterval = 0
    }

    private static let picture = 1.0 / 60
    let moves: Animation

    func animate<V: VectorArithmetic>(value: V, time: TimeInterval, context: inout AnimationContext<V>) -> V? {
        var clock = context.state[Clock.self]
        if clock.last == 0, time > Self.picture { clock.late = time - Self.picture }
        clock.last = time
        context.state[Clock.self] = clock
        return moves.animate(value: value, time: time - clock.late, context: &context)
    }
}

private struct InStep: CustomAnimation {
    private enum Began: AnimationStateKey {
        static let defaultValue: TimeInterval = 0
    }

    let moves: Animation
    let over: TimeInterval

    func animate<V: VectorArithmetic>(value: V, time: TimeInterval, context: inout AnimationContext<V>) -> V? {
        let now = moves.animate(value: value, time: time, context: &context)
        return time - context.state[Began.self] < over ? now ?? value : nil
    }

    func velocity<V: VectorArithmetic>(value: V, time: TimeInterval, context: AnimationContext<V>) -> V? {
        moves.velocity(value: value, time: time, context: context)
    }

    func shouldMerge<V: VectorArithmetic>(previous: Animation, value: V, time: TimeInterval, context: inout AnimationContext<V>) -> Bool {
        context.state[Began.self] = time
        return moves.shouldMerge(previous: previous, value: value, time: time, context: &context)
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
