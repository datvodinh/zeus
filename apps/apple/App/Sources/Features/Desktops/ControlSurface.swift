import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Where the cursor is on the desktop you drive, in the desktop's own pixels; the picture and the trackpad share it.
@MainActor
@Observable
final class ControlPointer {
    var at: CGPoint?
}

/// Input on a desktop, in the desktop's own pixels. On the picture, touch: tap clicks, double tap double-clicks, a
/// long press right-clicks, one finger drags, two fingers scroll. As a trackpad (the pad under the picture, or the
/// whole picture in trackpad mode): one finger moves the cursor, tap clicks there.
struct ControlSurface: View {
    @Environment(\.controlMode) private var mode
    @Environment(ControlPointer.self) private var pointer
    let size: CGSize
    let send: (ScreenInputEvent) -> Void
    /// The pad under the picture: it only moves the cursor, which the picture draws.
    var pad = false

    var body: some View {
        GeometryReader { g in
            let fit = min(g.size.width / max(size.width, 1), g.size.height / max(size.height, 1))
            let at = cursor
            #if os(iOS)
                let direct = !pad && mode != .trackpad
                let speed = 1.6 / max(pad ? g.size.width / max(size.width, 1) : fit, 0.01)
            #endif
            ZStack(alignment: .topLeading) {
                #if os(iOS)
                    GestureSurface(
                        tap: { p in
                            let q = direct ? pixel(p, g.size) : cursor
                            if direct, mode == .split { pointer.at = q }
                            send(ScreenInputEvent(action: "click", x: Int(q.x), y: Int(q.y)))
                        },
                        double: { p in
                            let q = direct ? pixel(p, g.size) : cursor
                            send(ScreenInputEvent(action: "double", x: Int(q.x), y: Int(q.y)))
                        },
                        long: { p in
                            let q = direct ? pixel(p, g.size) : cursor
                            send(ScreenInputEvent(action: "click", x: Int(q.x), y: Int(q.y), button: "right"))
                        },
                        pan: { phase, start, now, delta in
                            if direct {
                                guard phase == .ended else { return }
                                let a = pixel(start, g.size)
                                let b = pixel(now, g.size)
                                send(ScreenInputEvent(action: "drag", x: Int(a.x), y: Int(a.y), toX: Int(b.x), toY: Int(b.y)))
                            } else {
                                let c = cursor
                                let next = CGPoint(
                                    x: min(max(0, c.x + delta.x * speed), size.width),
                                    y: min(max(0, c.y + delta.y * speed), size.height))
                                pointer.at = next
                                if phase == .ended { send(ScreenInputEvent(action: "move", x: Int(next.x), y: Int(next.y))) }
                            }
                        },
                        scroll: { p, dy in
                            let q = direct ? pixel(p, g.size) : cursor
                            send(ScreenInputEvent(action: "scroll", x: Int(q.x), y: Int(q.y), dy: Int(-dy)))
                        }
                    )
                #else
                    ScreenInputLayer(size: size, send: send)
                #endif
                if !pad, mode != .touch {
                    let ox = (g.size.width - size.width * fit) / 2
                    let oy = (g.size.height - size.height * fit) / 2
                    Image(systemName: "cursorarrow")
                        .font(.scaled(size: 18, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .shadow(radius: 2)
                        .position(x: ox + at.x * fit + 6, y: oy + at.y * fit + 9)
                        .allowsHitTesting(false)
                        .accessibilityHidden(true)
                        .accessibilityIdentifier("control-cursor")
                }
            }
        }
        .region(pad ? "trackpad" : "screen-input")
    }

    /// The cursor, in the middle of the desktop until it first moves.
    private var cursor: CGPoint { pointer.at ?? CGPoint(x: size.width / 2, y: size.height / 2) }

    /// A point on the picture as the desktop's pixel under it.
    private func pixel(_ p: CGPoint, _ view: CGSize) -> CGPoint {
        let scale = max(min(view.width / max(size.width, 1), view.height / max(size.height, 1)), 0.01)
        let ox = (view.width - size.width * scale) / 2
        let oy = (view.height - size.height * scale) / 2
        return CGPoint(x: ((p.x - ox) / scale).rounded(), y: ((p.y - oy) / scale).rounded())
    }
}

/// How your fingers reach the desktop: straight on the picture, the whole picture as a trackpad, or (iPhone upright)
/// the picture for taps with a trackpad under it.
enum ControlMode {
    case touch, trackpad, split
}

private struct ControlModeKey: EnvironmentKey {
    static let defaultValue = ControlMode.touch
}

extension EnvironmentValues {
    var controlMode: ControlMode {
        get { self[ControlModeKey.self] }
        set { self[ControlModeKey.self] = newValue }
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
