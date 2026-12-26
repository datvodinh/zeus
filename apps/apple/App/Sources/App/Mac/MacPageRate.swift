#if os(macOS)
    import AppKit
    import AppRules
    import QuartzCore

    /// Stands between the app and what a display link is asked for. AppKit slows its own link down with a page that glides
    /// to its rest, and there is no other way to tell it not to.
    @MainActor
    enum MacPageRate {
        static func stays() {
            guard let set = class_getInstanceMethod(CADisplayLink.self, #selector(setter: CADisplayLink.preferredFrameRateRange)),
                let ours = class_getInstanceMethod(CADisplayLink.self, #selector(CADisplayLink.setOnTheWay(_:)))
            else { return }
            method_exchangeImplementations(set, ours)
        }

        fileprivate static func range(for asked: CAFrameRateRange) -> CAFrameRateRange {
            let screen = Float(NSScreen.screens.map(\.maximumFramesPerSecond).max() ?? 60)
            let frames = PageRate.frames(asked: asked.maximum, moves: MacPointer.moves, screen: screen)
            return frames == asked.maximum ? asked : CAFrameRateRange(minimum: frames * 2 / 3, maximum: frames, preferred: frames)
        }
    }

    extension CADisplayLink {
        /// Changes places with the setter: the call to itself in here is QuartzCore's own.
        @objc fileprivate func setOnTheWay(_ asked: CAFrameRateRange) {
            setOnTheWay(Thread.isMainThread ? MainActor.assumeIsolated { MacPageRate.range(for: asked) } : asked)
        }
    }
#endif
