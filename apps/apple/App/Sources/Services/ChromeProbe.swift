#if DEBUG && os(iOS)
    import DesignSystem
    import SwiftUI
    import UIKit

    /// E2E only, on every frame: when the bars show or hide, next to the navigation changes; how long a feed that opens
    /// stands away from its end, and how many are in memory; how far it goes with the keyboard; in how many places and
    /// heights it stands on its way as the page makes room; and rows that leap to their place.
    @MainActor @Observable
    final class ChromeProbe {
        static let shared = ChromeProbe()
        static let on = ProcessInfo.processInfo.environment["E2E_BROKER_URL"] != nil

        private(set) var log = ""
        @ObservationIgnored private var link: CADisplayLink?
        @ObservationIgnored private let start = CACurrentMediaTime()
        @ObservationIgnored private var last = ""
        @ObservationIgnored private var ticked = 0.0
        @ObservationIgnored private var drawn = 0.0
        @ObservationIgnored private var watchUntil = 0.0
        @ObservationIgnored private var look: [Int] = []
        @ObservationIgnored private var up = false
        @ObservationIgnored private var feedAt: CGFloat = 0
        @ObservationIgnored private var ride: [CGFloat] = []
        @ObservationIgnored private var rideUntil = 0.0
        @ObservationIgnored private var fold: [CGFloat] = []
        @ObservationIgnored private var tall: [CGFloat] = []
        @ObservationIgnored private var foldUntil = 0.0
        @ObservationIgnored private weak var feed: UIView?
        @ObservationIgnored private var opened = 0.0
        @ObservationIgnored private var late = 0
        @ObservationIgnored private var off: CGFloat = 0
        @ObservationIgnored private let feeds = NSHashTable<AnyObject>.weakObjects()

        func begin() {
            guard Self.on, link == nil else { return }
            let l = CADisplayLink(target: Ticker(self), selector: #selector(Ticker.tick))
            l.add(to: .main, forMode: .common)
            link = l
        }

        func keeps(_ stand: FeedStand) { feeds.add(stand) }

        func mark(_ what: String) {
            note("mark \(what)")
            counted()
        }

        /// The time in which the app drew: when its Mac stands still, a hole counts as two frames.
        private func counted() { note("drawn \(Int(drawn * 1000))") }

        func note(_ what: String) {
            guard Self.on else { return }
            append(what)
        }

        /// The launch cover lifts: for the next 2 s every frame the tab bar moves in is noted.
        func uncovered(_ frames: Int) {
            guard Self.on else { return }
            append("uncovered after \(frames) frames")
            look = TabBarLook.now()
            watchUntil = CACurrentMediaTime() + 2
        }

        private func append(_ s: String) {
            log += "\(Int((CACurrentMediaTime() - start) * 1000)) \(s);"
            if log.count > 8000 { log = String(log.suffix(6000)) }
        }

        fileprivate func tick() {
            let at = CACurrentMediaTime()
            drawn += min(at - ticked, 0.034)
            ticked = at
            let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            guard let w = scenes.compactMap(\.keyWindow).first else { return }
            let views = Self.views(in: w)
            let tab = views.contains { $0 is UITabBar && Self.shown($0, in: w) }
            let nav = views.contains { $0 is UINavigationBar && Self.shown($0, in: w) }
            let s = "tab=\(tab ? 1 : 0) nav=\(nav ? 1 : 0)"
            if s != last {
                last = s
                append(s)
                counted()
            }
            if let hook = views.first(where: { $0 is ScrollHook.Hook }) {
                opens(hook)
                rides(Self.top(hook, in: w))
                folded(hook)
            }
            guard CACurrentMediaTime() < watchUntil else { return }
            let now = TabBarLook.now()
            if now != look {
                look = now
                append("bar moved")
            }
        }

        private func opens(_ hook: UIView) {
            let now = CACurrentMediaTime()
            if hook !== feed {
                feed = hook
                opened = now
                (late, off) = (0, 0)
            }
            guard opened > 0 else { return }
            let left = Self.left(hook)
            if abs(left) > 8 { (late, off) = (Int((now - opened) * 1000), max(off, abs(left))) }
            guard now > opened + 2 else { return }
            opened = 0
            append("opens \(late) \(Int(off))")
            append("feeds \(feeds.allObjects.count)")
        }

        private func rides(_ now: CGFloat) {
            if up != Keyboard.up {
                up = Keyboard.up
                ride = [feedAt]
                rideUntil = CACurrentMediaTime() + 1.2
            }
            feedAt = now
            guard rideUntil > 0 else { return }
            ride.append(now)
            guard CACurrentMediaTime() > rideUntil, let from = ride.first, let low = ride.min(), let high = ride.max() else { return }
            rideUntil = 0
            append("ride \(up ? "up" : "down") \(Int(from)) \(Int(now)) \(Int(low)) \(Int(high))")
        }

        /// Something in the feed on screen starts to unfold or to fold.
        func folds() {
            fold = [feedAt]
            tall = feed.flatMap { Self.scroll($0) }.map { [$0.contentSize.height] } ?? []
            foldUntil = CACurrentMediaTime() + 1
        }

        private func folded(_ hook: UIView) {
            guard foldUntil > 0 else { return }
            if feedAt != fold.last { fold.append(feedAt) }
            if let now = Self.scroll(hook)?.contentSize.height, now != tall.last { tall.append(now) }
            guard CACurrentMediaTime() > foldUntil, let from = fold.first else { return }
            foldUntil = 0
            append("fold \(Int(from)) \(Int(feedAt)) \(Self.between(fold)) \(Self.between(tall))")
        }

        private static func between(_ way: [CGFloat]) -> Int {
            guard let from = way.first, let to = way.last else { return 0 }
            return way.count { abs($0 - from) > 2 && abs($0 - to) > 2 }
        }

        private static func scroll(_ hook: UIView) -> UIScrollView? {
            var v = hook.superview
            while let x = v, !(x is UIScrollView) { v = x.superview }
            return v as? UIScrollView
        }

        private static func left(_ hook: UIView) -> CGFloat {
            guard let s = scroll(hook) else { return 0 }
            return s.contentSize.height + s.adjustedContentInset.bottom - s.bounds.maxY
        }

        private static func top(_ v: UIView, in w: UIWindow) -> CGFloat {
            (v.layer.presentation() ?? v.layer).convert(CGPoint.zero, to: w.layer.presentation() ?? w.layer).y
        }

        private static func views(in v: UIView) -> [UIView] {
            var out: [UIView] = []
            var stack = [v]
            while let x = stack.popLast() {
                if x is UITabBar || x is UINavigationBar || x is ScrollHook.Hook { out.append(x) } else { stack.append(contentsOf: x.subviews) }
            }
            return out
        }

        private static func shown(_ v: UIView, in w: UIWindow) -> Bool {
            var opacity: Float = 1
            var x: UIView? = v
            while let c = x {
                if c.isHidden { return false }
                opacity *= c.layer.presentation()?.opacity ?? c.layer.opacity
                x = c.superview
            }
            guard opacity > 0.5, v.window === w else { return false }
            let layer = v.layer.presentation() ?? v.layer
            let root = w.layer.presentation() ?? w.layer
            let r = layer.convert(layer.bounds, to: root)
            return r.height > 1 && r.intersection(w.bounds).height >= r.height * 0.5
        }
    }

    private final class Ticker: NSObject {
        weak var probe: ChromeProbe?

        init(_ probe: ChromeProbe) { self.probe = probe }

        @MainActor @objc func tick() { probe?.tick() }
    }

    /// The probe's log as a 1 pt element the tests read.
    struct ChromeProbeMark: View {
        var body: some View {
            Color.clear
                .frame(width: 1, height: 1)
                .accessibilityElement()
                .accessibilityIdentifier("chrome-log")
                .accessibilityLabel(ChromeProbe.shared.log)
                .allowsHitTesting(false)
                .onAppear { ChromeProbe.shared.begin() }
        }
    }
#endif
