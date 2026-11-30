import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Input on a desktop's picture, in the desktop's own pixels. Touch: tap clicks, double tap double-clicks, a long
/// press right-clicks, one finger drags, two fingers scroll. Trackpad: one finger moves a cursor, tap clicks there.
struct ControlSurface: View {
    @Environment(\.controlMode) private var mode
    let size: CGSize
    let send: (ScreenInputEvent) -> Void
    @State private var cursor: CGPoint?
    @State private var dragStart: CGPoint?

    var body: some View {
        GeometryReader { g in
            let at = cursor ?? CGPoint(x: g.size.width / 2, y: g.size.height / 2)
            ZStack(alignment: .topLeading) {
                #if os(iOS)
                    GestureSurface(
                        tap: { p in
                            if mode == .trackpad { click(at, g.size) } else { click(p, g.size) }
                        },
                        double: { p in
                            let q = map(mode == .trackpad ? at : p, g.size)
                            send(ScreenInputEvent(action: "double", x: q.x, y: q.y))
                        },
                        long: { p in
                            let q = map(mode == .trackpad ? at : p, g.size)
                            send(ScreenInputEvent(action: "click", x: q.x, y: q.y, button: "right"))
                        },
                        pan: { phase, start, now, delta in
                            if mode == .trackpad {
                                let next = CGPoint(
                                    x: min(max(0, at.x + delta.x * 1.6), g.size.width),
                                    y: min(max(0, at.y + delta.y * 1.6), g.size.height))
                                cursor = next
                                if phase == .ended {
                                    let q = map(next, g.size)
                                    send(ScreenInputEvent(action: "move", x: q.x, y: q.y))
                                }
                            } else if phase == .ended {
                                let a = map(start, g.size)
                                let b = map(now, g.size)
                                send(ScreenInputEvent(action: "drag", x: a.x, y: a.y, toX: b.x, toY: b.y))
                            }
                        },
                        scroll: { p, dy in
                            let q = map(mode == .trackpad ? at : p, g.size)
                            send(ScreenInputEvent(action: "scroll", x: q.x, y: q.y, dy: Int(-dy)))
                        }
                    )
                #else
                    ScreenInputLayer(size: size, send: send)
                #endif
                if mode == .trackpad {
                    Image(systemName: "cursorarrow")
                        .font(.scaled(size: 18, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .shadow(radius: 2)
                        .position(x: at.x + 6, y: at.y + 9)
                        .allowsHitTesting(false)
                        .accessibilityIdentifier("control-cursor")
                }
            }
        }
        .region("screen-input")
    }

    private func click(_ p: CGPoint, _ view: CGSize) {
        let q = map(p, view)
        send(ScreenInputEvent(action: "click", x: q.x, y: q.y))
    }

    private func map(_ p: CGPoint, _ view: CGSize) -> (x: Int, y: Int) {
        let scale = min(view.width / size.width, view.height / size.height)
        let ox = (view.width - size.width * scale) / 2
        let oy = (view.height - size.height * scale) / 2
        return (Int(((p.x - ox) / scale).rounded()), Int(((p.y - oy) / scale).rounded()))
    }
}

#if os(iOS)
    /// UIKit's recognizers for what SwiftUI gestures can't tell apart: one finger from two, a tap from a double tap.
    private struct GestureSurface: UIViewRepresentable {
        enum Phase { case changed, ended }
        let tap: (CGPoint) -> Void
        let double: (CGPoint) -> Void
        let long: (CGPoint) -> Void
        let pan: (Phase, CGPoint, CGPoint, CGPoint) -> Void
        let scroll: (CGPoint, CGFloat) -> Void

        func makeUIView(context: Context) -> UIView {
            let v = UIView()
            v.backgroundColor = .clear
            let c = context.coordinator
            let double = UITapGestureRecognizer(target: c, action: #selector(Coordinator.double(_:)))
            double.numberOfTapsRequired = 2
            let tap = UITapGestureRecognizer(target: c, action: #selector(Coordinator.tap(_:)))
            tap.require(toFail: double)
            let long = UILongPressGestureRecognizer(target: c, action: #selector(Coordinator.long(_:)))
            let pan = UIPanGestureRecognizer(target: c, action: #selector(Coordinator.pan(_:)))
            pan.maximumNumberOfTouches = 1
            let scroll = UIPanGestureRecognizer(target: c, action: #selector(Coordinator.scroll(_:)))
            scroll.minimumNumberOfTouches = 2
            for g in [double, tap, long, pan, scroll] { v.addGestureRecognizer(g) }
            return v
        }

        func updateUIView(_ uiView: UIView, context: Context) {
            context.coordinator.surface = self
        }

        func makeCoordinator() -> Coordinator { Coordinator(self) }

        @MainActor
        final class Coordinator: NSObject {
            var surface: GestureSurface
            private var start = CGPoint.zero
            private var last = CGPoint.zero

            init(_ s: GestureSurface) { surface = s }

            @objc func tap(_ g: UITapGestureRecognizer) { surface.tap(g.location(in: g.view)) }
            @objc func double(_ g: UITapGestureRecognizer) { surface.double(g.location(in: g.view)) }
            @objc func long(_ g: UILongPressGestureRecognizer) {
                if g.state == .began { surface.long(g.location(in: g.view)) }
            }

            @objc func pan(_ g: UIPanGestureRecognizer) {
                let p = g.location(in: g.view)
                switch g.state {
                case .began:
                    start = p
                    last = p
                case .changed:
                    surface.pan(.changed, start, p, CGPoint(x: p.x - last.x, y: p.y - last.y))
                    last = p
                case .ended, .cancelled:
                    surface.pan(.ended, start, p, CGPoint(x: p.x - last.x, y: p.y - last.y))
                default:
                    break
                }
            }

            @objc func scroll(_ g: UIPanGestureRecognizer) {
                guard g.state == .ended || g.state == .changed else { return }
                let t = g.translation(in: g.view)
                if abs(t.y) >= 24 || g.state == .ended {
                    surface.scroll(g.location(in: g.view), t.y)
                    g.setTranslation(.zero, in: g.view)
                }
            }
        }
    }
#endif
