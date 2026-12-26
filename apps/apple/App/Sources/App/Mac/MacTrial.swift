#if os(macOS)
    import AppKit

    /// Trial only: ways to compare in one build, picked with the environment variable ZEUS_TRIAL (words with commas).
    @MainActor
    final class MacTrial: NSObject {
        static let shared = MacTrial()
        nonisolated static let words = Set((ProcessInfo.processInfo.environment["ZEUS_TRIAL"] ?? "").split(separator: ",").map(String.init))

        private var link: CADisplayLink?
        private var owed = CGPoint.zero
        private var last: NSEvent?
        private weak var scroll: NSScrollView?
        private var quiet = 0

        func starts() {
            guard Self.words.contains("pace") || Self.words.contains("glide") else { return }
            NSEvent.addLocalMonitorForEvents(matching: .scrollWheel) { event in
                nonisolated(unsafe) let event = event
                return MainActor.assumeIsolated { Self.shared.takes(event) } ? nil : event
            }
        }

        private func takes(_ event: NSEvent) -> Bool {
            let moves = event.phase == .changed || event.momentumPhase == .changed || event.phase.isEmpty && event.momentumPhase.isEmpty
            guard moves, let window = event.window, event.hasPreciseScrollingDeltas else {
                sends(all: true)
                return false
            }
            if link == nil || scroll?.window !== window {
                let under = window.contentView?.superview?.hitTest(event.locationInWindow)
                scroll = under?.enclosingScrollView ?? under as? NSScrollView
            }
            guard scroll != nil else { return false }
            owed.x += event.scrollingDeltaX
            owed.y += event.scrollingDeltaY
            last = event
            quiet = 0
            if link == nil {
                let new = window.contentView?.displayLink(target: self, selector: #selector(tick))
                new?.add(to: .main, forMode: .common)
                link = new
            }
            return true
        }

        @objc private func tick() {
            sends(all: false)
            quiet += 1
            guard quiet > 30 else { return }
            link?.invalidate()
            link = nil
        }

        private func sends(all: Bool) {
            guard owed != .zero, let scroll, let copy = last?.cgEvent?.copy() else { return }
            let share: CGFloat = all || Self.words.contains("pace") ? 1 : 0.5
            let part = CGPoint(x: Self.step(owed.x, share), y: Self.step(owed.y, share))
            owed.x -= part.x
            owed.y -= part.y
            copy.setIntegerValueField(.scrollWheelEventPointDeltaAxis1, value: Int64(part.y))
            copy.setIntegerValueField(.scrollWheelEventPointDeltaAxis2, value: Int64(part.x))
            copy.setDoubleValueField(.scrollWheelEventFixedPtDeltaAxis1, value: part.y / 10)
            copy.setDoubleValueField(.scrollWheelEventFixedPtDeltaAxis2, value: part.x / 10)
            if let event = NSEvent(cgEvent: copy) { scroll.scrollWheel(with: event) }
        }

        private static func step(_ owed: CGFloat, _ share: CGFloat) -> CGFloat {
            abs(owed) <= 1 || share == 1 ? owed.rounded() == 0 ? owed : owed.rounded() : (owed * share).rounded(.awayFromZero)
        }
    }
#endif
