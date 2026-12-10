import DesignSystem
import SwiftUI

/// Swipe a message to the right to reply to it, as in Messages: it follows the finger up to 64, the reply arrow fills
/// in under it, a tick past 56, and letting go there replies. Starts only on a sideways swipe away from the screen's
/// edge, so scrolling and the back swipe keep working.
struct SwipeReply: ViewModifier {
    @Environment(Nav.self) private var nav
    let ref: MessageRef?
    @State private var dx: CGFloat = 0

    private static let reach: CGFloat = 56

    func body(content: Content) -> some View {
        #if os(iOS)
            if let ref {
                content
                    .offset(x: dx)
                    .background(alignment: .leading) {
                        Image(systemName: "arrowshape.turn.up.left.fill")
                            .font(.scaled(size: 15, weight: .semibold))
                            .foregroundStyle(Theme.text2)
                            .frame(width: 32, height: 32)
                            .background(Circle().fill(Theme.bg3))
                            .scaleEffect(0.6 + 0.4 * min(1, dx / Self.reach))
                            .opacity(min(1, dx / Self.reach))
                            .offset(x: min(dx, Self.reach) - 44)
                            .accessibilityHidden(true)
                    }
                    .gesture(
                        SidePan { x in
                            dx = x < Self.reach ? x : Self.reach + (x - Self.reach) * 0.15
                        } ended: {
                            if dx >= Self.reach {
                                MessageActions.shared.reply(ref)
                                nav.focusComposer += 1
                            }
                            withAnimation(.spring(duration: 0.3)) { dx = 0 }
                        }
                    )
                    .sensoryFeedback(.impact(weight: .light), trigger: dx >= Self.reach) { was, now in !was && now }
            } else {
                content
            }
        #else
            content
        #endif
    }
}

extension View {
    func swipeReply(_ ref: MessageRef?) -> some View { modifier(SwipeReply(ref: ref)) }
}

#if os(iOS)
    private struct SidePan: UIGestureRecognizerRepresentable {
        let moved: (CGFloat) -> Void
        let ended: () -> Void

        func makeCoordinator(converter: CoordinateSpaceConverter) -> Side { Side() }

        func makeUIGestureRecognizer(context: Context) -> UIPanGestureRecognizer {
            let g = UIPanGestureRecognizer()
            g.delegate = context.coordinator
            return g
        }

        func handleUIGestureRecognizerAction(_ g: UIPanGestureRecognizer, context: Context) {
            switch g.state {
            case .began, .changed: moved(max(0, g.translation(in: g.view).x))
            case .ended, .cancelled, .failed: ended()
            default: break
            }
        }

        @MainActor
        final class Side: NSObject, UIGestureRecognizerDelegate {
            func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
                guard let pan = g as? UIPanGestureRecognizer, let window = g.view?.window else { return false }
                let v = pan.velocity(in: g.view)
                return v.x > 0 && v.x > abs(v.y) * 2 && pan.location(in: window).x > 40
            }
        }
    }
#endif
