#if os(macOS)
    import AppKit
    import QuartzCore

    /// Trial only. Below about 300 points a second AppKit moves a page only in every second to fourth frame.
    /// `rate`: every display link of the app runs at the full rate. `link`: a link of our own asks for it while a page moves.
    /// `drive`: small steps are taken from AppKit and shown one frame each by us. `drive-all`: all steps are.
    @MainActor
    final class MacSlowEnd: NSObject {
        nonisolated static let full = CAFrameRateRange(minimum: 80, maximum: 120, preferred: 120)
        private static let shared = MacSlowEnd()
        private let most: CGFloat = MacTrial.words.contains("drive-all") ? .infinity : 4
        private weak var page: NSScrollView?
        private var link: CADisplayLink?
        private weak var linked: NSScrollView?
        private var owed: CGFloat = 0
        private var asked = 0.0
        private var ours = false

        static func starts() {
            let words = MacTrial.words
            if let set = class_getInstanceMethod(CADisplayLink.self, #selector(setter: CADisplayLink.preferredFrameRateRange)),
                let ours = class_getInstanceMethod(CADisplayLink.self, #selector(CADisplayLink.setTrialRate(_:))),
                words.contains("log") || words.contains("rate")
            {
                method_exchangeImplementations(set, ours)
            }
            guard !words.isDisjoint(with: ["link", "drive", "drive-all"]) else { return }
            shared.follows()
        }

        private func follows() {
            let center = NotificationCenter.default
            center.addObserver(self, selector: #selector(begins), name: NSScrollView.willStartLiveScrollNotification, object: nil)
            center.addObserver(self, selector: #selector(moves), name: NSScrollView.didLiveScrollNotification, object: nil)
            guard !MacTrial.words.isDisjoint(with: ["drive", "drive-all"]) else { return }
            NSEvent.addLocalMonitorForEvents(matching: .scrollWheel) { event in
                MainActor.assumeIsolated { Self.shared.takes(event) } ? nil : event
            }
        }

        @objc private func begins(_ note: Notification) {
            page = note.object as? NSScrollView
            (owed, ours) = (0, false)
            runs()
        }

        @objc private func moves(_ note: Notification) {
            if page == nil { page = note.object as? NSScrollView }
            runs()
        }

        private func runs() {
            asked = MacTrial.now
            guard let page else { return }
            if link == nil || linked !== page {
                link?.invalidate()
                let new = page.displayLink(target: self, selector: #selector(ticks))
                new.preferredFrameRateRange = Self.full
                new.add(to: .main, forMode: .common)
                (link, linked) = (new, page)
            }
            link?.isPaused = false
        }

        /// Whether this step is ours. AppKit keeps the first and the last of a gesture, and what goes past an edge.
        private func takes(_ event: NSEvent) -> Bool {
            guard event.hasPreciseScrollingDeltas, event.phase == .changed || event.momentumPhase == .changed, let page else { return false }
            let by = event.scrollingDeltaY
            let to = page.contentView.bounds.offsetBy(dx: 0, dy: -owed - by)
            let free = abs(page.contentView.constrainBoundsRect(to).minY - to.minY) < 1
            guard free, abs(by) <= (ours ? most * 2 : most), abs(event.scrollingDeltaX) <= abs(by) else {
                ours = false
                return false
            }
            ours = true
            owed += by
            MacTrial.line(String(format: "D %.1f %.2f", MacTrial.now, by))
            runs()
            return true
        }

        @objc private func ticks(_ link: CADisplayLink) {
            MacTrial.note("tick")
            guard owed != 0, let page else {
                if MacTrial.now - asked > 400 { link.isPaused = true }
                return
            }
            let clip = page.contentView
            let scale = page.window?.backingScaleFactor ?? 2
            let to = ((clip.bounds.minY - owed) * scale).rounded() / scale
            let by = clip.bounds.minY - to
            guard by != 0 else { return }
            owed -= by
            clip.scroll(to: NSPoint(x: clip.bounds.minX, y: to))
            page.reflectScrolledClipView(clip)
            NotificationCenter.default.post(name: NSScrollView.didLiveScrollNotification, object: page)
        }
    }

    extension CADisplayLink {
        /// Changes places with the setter: the call to itself in here is QuartzCore's own.
        @objc fileprivate func setTrialRate(_ range: CAFrameRateRange) {
            if Thread.isMainThread {
                MainActor.assumeIsolated {
                    MacTrial.line(String(format: "R %.1f %.0f %.0f %.0f", MacTrial.now, range.minimum, range.maximum, range.preferred ?? 0))
                }
            }
            setTrialRate(MacTrial.words.contains("rate") ? MacSlowEnd.full : range)
        }
    }
#endif
