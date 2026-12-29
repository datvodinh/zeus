import DesignSystem
import Mochi
import QuartzCore
import SwiftUI

/// Two lights of the text's color behind the sign-in window, on a slow way there and back. Core Animation moves them, so the
/// app does nothing for it while the window waits.
@MainActor
final class Lights {
    private static let wide = 0.74
    private static let seconds = [26.0, 34.0]
    let sheet = CALayer()
    private let lights = [CAGradientLayer(), CAGradientLayer()]
    private var size = CGSize.zero
    private var moves = false

    init() {
        sheet.masksToBounds = true
        sheet.isGeometryFlipped = Kit.pointer
        for light in lights {
            light.type = .radial
            light.startPoint = CGPoint(x: 0.5, y: 0.5)
            light.endPoint = CGPoint(x: 1, y: 1)
            sheet.addSublayer(light)
        }
    }

    func paint(_ color: Color, in values: EnvironmentValues) {
        let strong = [values.colorScheme == .dark ? 0.11 : 0.09, 0.08]
        quietly {
            for (light, strength) in zip(lights, strong) {
                light.colors = [strength, 0].map { color.opacity($0).resolve(in: values).cgColor }
            }
        }
    }

    func lay(in now: CGSize, moves on: Bool) {
        guard now != size || on != moves, now.width > 0, now.height > 0 else { return }
        (size, moves) = (now, on)
        let most = max(now.width, now.height)
        let side = Self.wide * most
        quietly {
            sheet.frame = CGRect(origin: .zero, size: now)
            for light in lights { light.bounds = CGRect(x: 0, y: 0, width: side, height: side) }
            lights[0].position = CGPoint(x: side / 2 - 0.16 * most, y: side / 2 - 0.34 * most)
            lights[1].position = CGPoint(x: now.width + 0.2 * most - side / 2, y: now.height + 0.38 * most - side / 2)
        }
        let far = CATransform3DScale(CATransform3DMakeTranslation(0.16 * most, 0.09 * most, 0), 1.14, 1.14, 1)
        let ways = [(CATransform3DIdentity, far), (far, CATransform3DIdentity)]
        for (i, light) in lights.enumerated() {
            light.removeAllAnimations()
            guard on else { continue }
            let drift = CABasicAnimation(keyPath: "transform")
            (drift.fromValue, drift.toValue) = (NSValue(caTransform3D: ways[i].0), NSValue(caTransform3D: ways[i].1))
            drift.duration = Self.seconds[i]
            drift.autoreverses = true
            drift.repeatCount = .infinity
            drift.timingFunction = CAMediaTimingFunction(name: .easeInEaseOut)
            drift.isRemovedOnCompletion = false
            light.add(drift, forKey: "drift")
        }
    }

    private func quietly(_ change: () -> Void) {
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        change()
        CATransaction.commit()
    }
}

#if os(macOS)
    struct SoftLight: NSViewRepresentable {
        final class Host: NSView {
            let lights = Lights()
            var moves = false { didSet { needsLayout = true } }

            override init(frame: CGRect) {
                super.init(frame: frame)
                wantsLayer = true
                layer?.addSublayer(lights.sheet)
            }

            @available(*, unavailable) required init?(coder: NSCoder) { nil }

            override func hitTest(_ point: NSPoint) -> NSView? { nil }

            override func layout() {
                super.layout()
                lights.lay(in: bounds.size, moves: moves)
            }
        }

        func makeNSView(context: Context) -> Host { Host(frame: .zero) }

        func updateNSView(_ view: Host, context: Context) {
            view.lights.paint(Theme.text, in: context.environment)
            view.moves = !context.environment.accessibilityReduceMotion && !Face.calm
        }
    }
#else
    struct SoftLight: UIViewRepresentable {
        final class Host: UIView {
            let lights = Lights()
            var moves = false { didSet { setNeedsLayout() } }

            override init(frame: CGRect) {
                super.init(frame: frame)
                isUserInteractionEnabled = false
                layer.addSublayer(lights.sheet)
            }

            @available(*, unavailable) required init?(coder: NSCoder) { nil }

            override func layoutSubviews() {
                super.layoutSubviews()
                lights.lay(in: bounds.size, moves: moves)
            }
        }

        func makeUIView(context: Context) -> Host { Host(frame: .zero) }

        func updateUIView(_ view: Host, context: Context) {
            view.lights.paint(Theme.text, in: context.environment)
            view.moves = !context.environment.accessibilityReduceMotion && !Face.calm
        }
    }
#endif
