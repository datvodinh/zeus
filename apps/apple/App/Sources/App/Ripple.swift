#if os(iOS)
    import DesignSystem
    import Tokens
    import UIKit

    @MainActor
    enum Ripple {
        static func open(_ window: UIWindow, from spot: CGPoint, _ change: () -> Void) {
            guard !UIAccessibility.isReduceMotionEnabled, let old = window.snapshotView(afterScreenUpdates: false) else {
                change()
                return
            }
            let box = window.bounds
            let far = hypot(max(spot.x, box.width - spot.x), max(spot.y, box.height - spot.y))
            let hole = CAShapeLayer()
            hole.fillRule = .evenOdd
            hole.path = around(spot, 0.5, in: box)
            old.frame = box
            old.layer.mask = hole
            window.addSubview(old)
            change()
            CATransaction.begin()
            CATransaction.setCompletionBlock { MainActor.assumeIsolated { old.removeFromSuperview() } }
            let grow = CABasicAnimation(keyPath: "path")
            grow.fromValue = hole.path
            grow.toValue = around(spot, far, in: box)
            grow.duration = Tokens.nativeMotionTravel
            grow.timingFunction = CAMediaTimingFunction(controlPoints: 0.3, 0.7, 0.2, 1)
            hole.path = around(spot, far, in: box)
            hole.add(grow, forKey: "grow")
            CATransaction.commit()
        }

        private static func around(_ spot: CGPoint, _ radius: CGFloat, in box: CGRect) -> CGPath {
            let path = CGMutablePath()
            path.addRect(box)
            path.addEllipse(in: CGRect(x: spot.x - radius, y: spot.y - radius, width: 2 * radius, height: 2 * radius))
            return path
        }
    }
#endif
