import DesignSystem
import SwiftUI

#if os(iOS)
    import ObjectiveC
    import UIKit
#endif

struct TabBarShown: ViewModifier {
    @Environment(Nav.self) private var nav
    @Environment(\.phoneTab) private var tab

    func body(content: Content) -> some View {
        #if os(iOS)
            if let tab {
                content.toolbar(nav.barHidden(tab) ? .hidden : .visible, for: .tabBar)
            } else {
                content
            }
        #else
            content
        #endif
    }
}

#if os(iOS)
    struct EdgeSwipe: ViewModifier {
        let on: Bool

        func body(content: Content) -> some View {
            content.background(EdgeSwipeSetter(on: on).frame(width: 0, height: 0).accessibilityHidden(true))
        }
    }

    private struct EdgeSwipeSetter: UIViewControllerRepresentable {
        let on: Bool

        func makeUIViewController(context: Context) -> Setter { Setter(on: on) }

        func updateUIViewController(_ v: Setter, context: Context) { v.on = on }

        final class Setter: UIViewController {
            var on: Bool { didSet { if on != oldValue { apply() } } }

            init(on: Bool) {
                self.on = on
                super.init(nibName: nil, bundle: nil)
            }

            required init?(coder: NSCoder) { nil }

            override func viewDidAppear(_ animated: Bool) {
                super.viewDidAppear(animated)
                apply()
            }

            private func apply() {
                guard let nav = navigationController else { return }
                EdgeSwipeGate.of(nav).set(on)
            }
        }
    }

    @MainActor
    private final class EdgeSwipeGate: NSObject, UIGestureRecognizerDelegate {
        private static var key: UInt8 = 0
        private weak var nav: UINavigationController?
        private var on = true

        static func of(_ nav: UINavigationController) -> EdgeSwipeGate {
            if let gate = objc_getAssociatedObject(nav, &key) as? EdgeSwipeGate { return gate }
            let gate = EdgeSwipeGate()
            gate.nav = nav
            objc_setAssociatedObject(nav, &key, gate, .OBJC_ASSOCIATION_RETAIN_NONATOMIC)
            return gate
        }

        func set(_ on: Bool) {
            self.on = on
            nav?.interactivePopGestureRecognizer?.delegate = self
            nav?.interactivePopGestureRecognizer?.isEnabled = on
            nav?.interactiveContentPopGestureRecognizer?.isEnabled = on
            #if DEBUG
                ChromeProbe.shared.note("swipe \(on ? "on" : "off")")
            #endif
        }

        func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
            let begins = on && (nav?.viewControllers.count ?? 0) > 1 && nav?.transitionCoordinator == nil
            #if DEBUG
                ChromeProbe.shared.note("swipe \(begins ? "begins" : "refused")")
            #endif
            return begins
        }
    }
#endif
