#if DEBUG && os(iOS)
    import DesignSystem
    import SwiftUI
    import UIKit

    /// E2E only, on every frame: when the tab bar and the navigation bar show or hide, next to the navigation changes;
    /// how long a feed that opens stands away from its end; and from where to where a feed goes, and how far on the way,
    /// while the keyboard comes or goes.
    @MainActor @Observable
    final class ChromeProbe {
        static let shared = ChromeProbe()
        static let on = ProcessInfo.processInfo.environment["E2E_BROKER_URL"] != nil

        private(set) var log = ""
        @ObservationIgnored private var link: CADisplayLink?
        @ObservationIgnored private let start = CACurrentMediaTime()
        @ObservationIgnored private var last = ""
        @ObservationIgnored private var watchUntil = 0.0
        @ObservationIgnored private var look: [Int] = []
        @ObservationIgnored private var up = false
        @ObservationIgnored private var feedAt: CGFloat = 0
        @ObservationIgnored private var ride: [CGFloat] = []
        @ObservationIgnored private var rideUntil = 0.0
        @ObservationIgnored private var fold: [CGFloat] = []
        @ObservationIgnored private var foldUntil = 0.0
        @ObservationIgnored private weak var feed: UIView?
        @ObservationIgnored private var opened = 0.0
        @ObservationIgnored private var late = 0
        @ObservationIgnored private var off: CGFloat = 0
        @ObservationIgnored private let feeds = NSHashTable<AnyObject>.weakObjects()
        @ObservationIgnored private let hooks = NSHashTable<AnyObject>.weakObjects()
        @ObservationIgnored private var tracks: [String] = []
        @ObservationIgnored private var trackAt = 0.0
        @ObservationIgnored private var arrowAt = 0.0
        @ObservationIgnored private var wayTo = ""

        func begin() {
            guard Self.on, link == nil else { return }
            let l = CADisplayLink(target: Ticker(self), selector: #selector(Ticker.tick))
            l.add(to: .main, forMode: .common)
            link = l
        }

        func keeps(_ stand: FeedStand) { feeds.add(stand) }

        func mark(_ what: String) { note("mark \(what)") }

        func arrow() { looks("arrow") }

        private func looks(_ what: String) {
            ends(wayTo)
            wayTo = what
            arrowAt = CACurrentMediaTime()
        }

        private func ends(_ what: String) {
            guard !tracks.isEmpty else { return }
            append("track \(wayTo) \(tracks.joined(separator: " "))")
            tracks = []
        }

        private func follows(_ hook: UIView, _ boxes: [UIView], in w: UIWindow) {
            let now = CACurrentMediaTime()
            if arrowAt > 0 {
                if let scroll = Self.scroll(hook), let content = Self.content(hook) {
                    let say = "\(Int(scroll.contentOffset.y)):\(Int(scroll.contentSize.height)):\(Self.drawn(content, in: scroll))"
                    if tracks.last?.hasSuffix("=" + say) != true { tracks.append("\(Int((now - arrowAt) * 1000))=\(say)") }
                }
                if now > arrowAt + 2.5 {
                    ends(wayTo)
                    arrowAt = 0
                }
                return
            }
            if trackAt > 0 {
                let col = Self.top(hook, in: w)
                let box = boxes.map { Self.top($0, in: w) }.max() ?? 0
                let say = "\(Int(col)):\(Int(box))"
                if tracks.last?.hasSuffix("=" + say) != true { tracks.append("\(Int((now - trackAt) * 1000))=\(say)") }
                if now > trackAt + 1.2 {
                    ends("keys")
                    trackAt = 0
                }
            }
        }

        func moves(_ what: String) {
            guard trackAt == 0, arrowAt == 0 else { return }
            wayTo = what
            trackAt = CACurrentMediaTime()
        }

        private static func scroll(_ hook: UIView) -> UIScrollView? {
            var v = hook.superview
            while let x = v, !(x is UIScrollView) { v = x.superview }
            return v as? UIScrollView
        }

        private static func content(_ hook: UIView) -> UIView? {
            var v: UIView = hook
            while let x = v.superview {
                if x is UIScrollView { return v }
                v = x
            }
            return nil
        }

        private static func drawn(_ content: UIView, in scroll: UIScrollView) -> Int {
            let inset = scroll.adjustedContentInset
            let seen = scroll.bounds.inset(by: UIEdgeInsets(top: inset.top, left: 0, bottom: inset.bottom, right: 0))
            var n = 0
            var stack = content.layer.sublayers ?? []
            while let l = stack.popLast() {
                if let subs = l.sublayers, !subs.isEmpty {
                    stack += subs
                } else {
                    let r = l.convert(l.bounds, to: scroll.layer)
                    if r.height > 1, r.width > 1, r.intersects(seen) { n += 1 }
                }
            }
            return n
        }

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
            let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            guard let w = scenes.compactMap(\.keyWindow).first else { return }
            let views = Self.views(in: w)
            let tab = views.contains { $0 is UITabBar && Self.shown($0, in: w) }
            let nav = views.contains { $0 is UINavigationBar && Self.shown($0, in: w) }
            let s = "tab=\(tab ? 1 : 0) nav=\(nav ? 1 : 0)"
            if s != last {
                last = s
                append(s)
            }
            if let hook = views.first(where: { $0 is ScrollHook.Hook }) {
                opens(hook)
                if up != Keyboard.up { moves(Keyboard.up ? "up" : "down") }
                rides(Self.top(hook, in: w))
                folded(feedAt)
                follows(hook, views.filter { $0 is UITextView }, in: w)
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
                hooks.add(hook)
                opened = now
                (late, off) = (0, 0)
                looks("open")
            }
            guard opened > 0 else { return }
            let left = Self.left(hook)
            if abs(left) > 8 { (late, off) = (Int((now - opened) * 1000), max(off, abs(left))) }
            guard now > opened + 2 else { return }
            opened = 0
            append("opens \(late) \(Int(off))")
            append("hooks \(hooks.allObjects.count)")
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
            foldUntil = CACurrentMediaTime() + 1
        }

        private func folded(_ now: CGFloat) {
            guard foldUntil > 0 else { return }
            if now != fold.last { fold.append(now) }
            guard CACurrentMediaTime() > foldUntil, let from = fold.first else { return }
            foldUntil = 0
            append("fold \(Int(from)) \(Int(now)) \(fold.count { abs($0 - from) > 2 && abs($0 - now) > 2 })")
        }

        private static func left(_ hook: UIView) -> CGFloat {
            var v = hook.superview
            while let x = v, !(x is UIScrollView) { v = x.superview }
            guard let s = v as? UIScrollView else { return 0 }
            return s.contentSize.height + s.adjustedContentInset.bottom - s.bounds.maxY
        }

        private static func top(_ v: UIView, in w: UIWindow) -> CGFloat {
            (v.layer.presentation() ?? v.layer).convert(CGPoint.zero, to: w.layer.presentation() ?? w.layer).y
        }

        private static func views(in v: UIView) -> [UIView] {
            var out: [UIView] = []
            var stack = [v]
            while let x = stack.popLast() {
                if x is UITabBar || x is UINavigationBar || x is ScrollHook.Hook || x is UITextView {
                    out.append(x)
                } else {
                    stack.append(contentsOf: x.subviews)
                }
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
