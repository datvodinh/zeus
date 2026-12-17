#if DEBUG && os(iOS)
    import DesignSystem
    import SwiftUI
    import UIKit

    /// E2E only: looks at the tab bar and the navigation bar on every frame and keeps when each one shows or hides, next
    /// to the navigation changes, so the transition tests can measure how long the chrome is missing.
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

        func begin() {
            guard Self.on, link == nil else { return }
            let l = CADisplayLink(target: Ticker(self), selector: #selector(Ticker.tick))
            l.add(to: .main, forMode: .common)
            link = l
        }

        func mark(_ what: String) { note("mark \(what)") }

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
            let tab = Self.views(UITabBar.self, in: w).contains { Self.shown($0, in: w) }
            let nav = Self.views(UINavigationBar.self, in: w).contains { Self.shown($0, in: w) }
            let s = "tab=\(tab ? 1 : 0) nav=\(nav ? 1 : 0)"
            if s != last {
                last = s
                append(s)
            }
            guard CACurrentMediaTime() < watchUntil else { return }
            let now = TabBarLook.now()
            if now != look {
                look = now
                append("bar moved")
            }
        }

        private static func views<T: UIView>(_ type: T.Type, in v: UIView) -> [T] {
            var out: [T] = []
            var stack = [v]
            while let x = stack.popLast() {
                if let t = x as? T { out.append(t) } else { stack.append(contentsOf: x.subviews) }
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
                .onAppear {
                    ChromeProbe.shared.begin()
                    PerfProbe.shared.begin()
                }
        }
    }
#endif
