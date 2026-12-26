#if os(macOS)
    import AppKit
    import QuartzCore

    /// Trial only. Something nobody can see that moves for as long as a page does, so that the display never thinks that
    /// nothing goes on: a step of the page that comes too late for one picture is then in the next.
    @MainActor
    enum MacBeat {
        private static let dot: CALayer = {
            let dot = CALayer()
            dot.frame = CGRect(x: 0, y: 0, width: 1, height: 1)
            dot.backgroundColor = CGColor(gray: 0.5, alpha: 0.003)
            return dot
        }()

        static func goes(_ on: Bool, beside page: NSScrollView?) {
            guard on, let under = page?.superview?.layer else {
                dot.removeFromSuperlayer()
                return
            }
            under.addSublayer(dot)
            let beat = CABasicAnimation(keyPath: "transform.translation.x")
            beat.fromValue = 0
            beat.toValue = 24
            beat.duration = 0.2
            beat.autoreverses = true
            beat.repeatCount = .infinity
            beat.preferredFrameRateRange = CAFrameRateRange(minimum: 80, maximum: 120, preferred: 120)
            dot.add(beat, forKey: "beat")
        }
    }
#endif
