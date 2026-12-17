import SwiftUI
import Tokens

/// The four motions (design system 69): every animation in the apps is one of them, so two things that move at the
/// same moment move alike. Their lengths are the `motion` tokens. A page (chat to thread) is the system's own push.
extension Animation {
    /// Something that appears or changes in place: a mark, a count, a label, a pressed state.
    public static var fade: Animation { .easeOut(duration: Tokens.nativeMotionFade) }

    /// Something that changes size or place: a message unfolding, a row arriving, the bar growing a line.
    public static var move: Animation { .spring(duration: Tokens.nativeMotionMove, bounce: 0) }

    /// A surface opening over the page: the plan, the commands, a live screen.
    public static var panelIn: Animation { .spring(duration: Tokens.nativeMotionPanelIn, bounce: 0) }

    /// The same surface leaving, which is quicker than it came.
    public static var panelOut: Animation { .spring(duration: Tokens.nativeMotionPanelOut, bounce: 0) }

    public static func panel(opening: Bool) -> Animation { opening ? .panelIn : .panelOut }

    /// The keyboard's own curve, for anything that moves because the keyboard does: the keyboard leads, and a bar
    /// that rides it on another timing is out of step with it for a moment.
    public static var keyboard: Animation { .interpolatingSpring(mass: 3, stiffness: 1000, damping: 500, initialVelocity: 0) }
}
