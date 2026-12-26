import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

struct SwipeReply: ViewModifier {
    @Environment(Nav.self) private var nav: Nav?
    let m: MessageRef
    @State private var dx: CGFloat = 0
    private static let reach: CGFloat = 56

    func body(content: Content) -> some View {
        #if os(iOS)
            if m.text.isEmpty {
                content
            } else {
                content
                    .offset(x: dx)
                    .background(alignment: .leading) {
                        Image(systemName: "arrowshape.turn.up.left")
                            .font(.system(size: 17, weight: .semibold))
                            .foregroundStyle(Theme.text2)
                            .scaleEffect(0.6 + 0.4 * min(1, dx / Self.reach))
                            .opacity(min(1, dx / Self.reach))
                            .offset(x: min(dx, Self.reach) - 40)
                            .accessibilityHidden(true)
                    }
                    .gesture(
                        SidePan { x in
                            dx = x < Self.reach ? x : Self.reach + (x - Self.reach) * 0.15
                        } ended: {
                            if dx >= Self.reach {
                                MessageActions.shared.reply(m)
                                nav?.focusComposer += 1
                            }
                            withAnimation(.settle) { dx = 0 }
                        }
                    )
                    .sensoryFeedback(.impact(weight: .light), trigger: dx >= Self.reach) { was, now in !was && now }
            }
        #else
            content
        #endif
    }
}

#if os(iOS)
    private struct SidePan: UIGestureRecognizerRepresentable {
        let moved: (CGFloat) -> Void
        let ended: () -> Void

        func makeCoordinator(converter: CoordinateSpaceConverter) -> Side { Side() }

        func makeUIGestureRecognizer(context: Context) -> UIPanGestureRecognizer {
            let pan = UIPanGestureRecognizer()
            pan.delegate = context.coordinator
            return pan
        }

        func handleUIGestureRecognizerAction(_ pan: UIPanGestureRecognizer, context: Context) {
            switch pan.state {
            case .began, .changed: moved(max(0, pan.translation(in: pan.view).x))
            case .ended, .cancelled, .failed: ended()
            default: break
            }
        }

        @MainActor
        final class Side: NSObject, UIGestureRecognizerDelegate {
            func gestureRecognizerShouldBegin(_ recognizer: UIGestureRecognizer) -> Bool {
                guard let pan = recognizer as? UIPanGestureRecognizer, let window = pan.view?.window else { return false }
                let v = pan.velocity(in: pan.view)
                return v.x > 0 && v.x > abs(v.y) * 2 && pan.location(in: window).x > 40
            }
        }
    }
#endif
