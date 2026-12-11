import AppRules
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

extension EnvironmentValues {
    /// iPhone: the tabs are being built behind the launch cover, so nothing is on screen yet.
    @Entry var warming = false
}

/// iPhone: builds every tab once behind the background when the tabs first appear. A tab is built on its first visit,
/// which drew a few frames with no navigation bar; after this every visit draws at once. The cover is the launch
/// screen's color and lifts when the tab bar is back on the first tab and still, so launch reads as one still screen
/// and then the app.
struct WarmTabs: ViewModifier {
    @Environment(Nav.self) private var nav
    @State private var warm = false

    func body(content: Content) -> some View {
        content
            .environment(\.warming, !warm)
            .overlay { if !warm { Theme.bg.ignoresSafeArea() } }
            .task {
                guard !warm else { return }
                let start = nav.tab
                var set = start
                #if os(iOS)
                    UIView.setAnimationsEnabled(false)
                    defer { UIView.setAnimationsEnabled(true) }
                #endif
                for t in [PhoneTab.projects, .inbox, .schedules, .machines] where t != start {
                    guard nav.tab == set else { break }
                    select(t)
                    set = t
                    try? await Task.sleep(for: .milliseconds(30))
                }
                if nav.tab == set { select(start) }
                try? await Task.sleep(for: .milliseconds(30))
                #if os(iOS)
                    let frames = await TabBarLook.still()
                    #if DEBUG
                        ChromeProbe.shared.uncovered(frames)
                    #endif
                #endif
                warm = true
            }
    }

    private func select(_ t: PhoneTab) {
        var now = Transaction()
        now.disablesAnimations = true
        withTransaction(now) { nav.tab = t }
    }
}

/// Runs an entrance when its page is on screen: on appear, or when the launch cover lifts over it. Building the tab
/// behind the cover doesn't count as a visit.
struct OnVisit: ViewModifier {
    @Environment(\.warming) private var warming
    @State private var here = false
    let start: () -> Void

    func body(content: Content) -> some View {
        content
            .onAppear {
                here = true
                if !warming { start() }
            }
            .onChange(of: warming) { _, w in if !w, here { start() } }
            .onDisappear { here = false }
    }
}

#if os(iOS)
    /// What the tab bar looks like on screen in this frame: the place and opacity of every layer in it.
    @MainActor
    enum TabBarLook {
        /// Returns once the bar has not moved for 4 frames, or after 0.7 s, with how many frames it looked at.
        @discardableResult
        static func still() async -> Int {
            let start = CACurrentMediaTime()
            var last = now()
            var same = 0
            var frames = 0
            while same < 4, CACurrentMediaTime() - start < 0.7 {
                try? await Task.sleep(for: .milliseconds(16))
                let look = now()
                frames += 1
                same = look == last ? same + 1 : 0
                last = look
            }
            return frames
        }

        static func now() -> [Int] {
            let windows = UIApplication.shared.connectedScenes.compactMap { ($0 as? UIWindowScene)?.keyWindow }
            guard let w = windows.first, let bar = find(in: w) else { return [] }
            let root = w.layer.presentation() ?? w.layer
            var out: [Int] = []
            var stack: [CALayer] = [bar.layer]
            while let l = stack.popLast() {
                let p = l.presentation() ?? l
                let r = p.convert(p.bounds, to: root)
                out += [r.minX, r.minY, r.width, r.height].map { $0.isFinite ? Int(($0 * 2).rounded()) : 0 }
                out.append(Int((p.opacity * 20).rounded()))
                stack.append(contentsOf: l.sublayers ?? [])
            }
            return out
        }

        private static func find(in root: UIView) -> UITabBar? {
            var stack = [root]
            while let v = stack.popLast() {
                if let bar = v as? UITabBar { return bar }
                stack.append(contentsOf: v.subviews)
            }
            return nil
        }
    }
#endif
