import SwiftUI
#if os(iOS)
import ObjectiveC
import UIKit
#endif

/// iPhone: shows or hides the tab bar from the stack's state (`Nav.barHidden`), the same on every screen in the stack.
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
/// iPhone: the edge swipe back on a pushed page. The thread and New thread pages draw their own back button and hide
/// the navigation bar, which also turns off the swipe; this turns it back on. The control page has none: there a drag
/// from the left edge belongs to the screen you drive.
struct EdgeSwipe: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        content.background(EdgeSwipeSetter(on: on).frame(width: 0, height: 0).accessibilityHidden(true))
    }
}

private struct EdgeSwipeSetter: UIViewControllerRepresentable {
    let on: Bool

    func makeUIViewController(context: Context) -> Setter { Setter(on: on) }

    func updateUIViewController(_ v: Setter, context: Context) {}

    final class Setter: UIViewController {
        private let on: Bool

        init(on: Bool) {
            self.on = on
            super.init(nibName: nil, bundle: nil)
        }

        required init?(coder: NSCoder) { nil }

        override func viewDidAppear(_ animated: Bool) {
            super.viewDidAppear(animated)
            guard let nav = navigationController else { return }
            EdgeSwipeGate.of(nav).set(on)
        }
    }
}

/// Decides when a navigation controller's edge swipe may begin. It lives as long as the controller, so a root page,
/// where nothing is left to pop, never begins one.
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
        Task { @MainActor [weak self] in
            try? await Task.sleep(for: .milliseconds(1200))
            guard let nav = self?.nav, let e = nav.interactivePopGestureRecognizer else { return }
            let c = nav.interactiveContentPopGestureRecognizer
            ChromeProbe.shared.note("diag \(type(of: e)) on=\(e.isEnabled) gate=\(e.delegate === self) view=\(e.view == nil ? "nil" : String(describing: type(of: e.view!))) win=\(e.view?.window != nil) | content on=\(c?.isEnabled ?? false) d=\(c?.delegate.map { String(describing: type(of: $0)) } ?? "nil") same=\(c === e) bar=\(nav.isNavigationBarHidden) tc=\(nav.transitionCoordinator != nil)")
        }
        #endif
    }

    func gestureRecognizer(_ g: UIGestureRecognizer, shouldReceive touch: UITouch) -> Bool {
        #if DEBUG
        ChromeProbe.shared.note("diag touch x=\(Int(touch.location(in: nil).x))")
        #endif
        return true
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
