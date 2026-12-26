#if os(macOS)
    import AppKit
    import QuartzCore

    /// Trial only. For as long as a page moves, `beat` moves something nobody can see and `link` only asks for every frame.
    /// The display should then never think that nothing goes on, and a step of the page that comes too late for one picture
    /// should be in the next.
    @MainActor
    enum MacBeat {
        private static let dot: CALayer = {
            let dot = CALayer()
            dot.frame = CGRect(x: 0, y: 0, width: 1, height: 1)
            dot.backgroundColor = CGColor(gray: 0.5, alpha: 0.003)
            return dot
        }()
        private static let ticks = Ticks()
        private static var link: CADisplayLink?
        private static let rate = CAFrameRateRange(minimum: 80, maximum: 120, preferred: 120)

        static func goes(_ on: Bool, beside page: NSScrollView?) {
            if MacTrial.words.contains("beat") { beats(on, beside: page) }
            if MacTrial.words.contains("link") { asks(on, beside: page) }
        }

        private static func beats(_ on: Bool, beside page: NSScrollView?) {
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
            beat.preferredFrameRateRange = rate
            dot.add(beat, forKey: "beat")
        }

        private static func asks(_ on: Bool, beside page: NSScrollView?) {
            link?.invalidate()
            link = on ? page?.displayLink(target: ticks, selector: #selector(Ticks.ticks)) : nil
            link?.preferredFrameRateRange = rate
            link?.add(to: .main, forMode: .common)
        }

        private final class Ticks: NSObject {
            @objc func ticks() {}
        }
    }
#endif
