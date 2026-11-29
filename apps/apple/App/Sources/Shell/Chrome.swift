import SwiftUI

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

/// iPhone: turns the edge swipe back off while this page is on screen. On the control page you drive a remote screen,
/// so a drag from the left edge belongs to it.
struct NoEdgeSwipe: ViewModifier {
    @State private var id = UUID()

    func body(content: Content) -> some View {
        content
            .onAppear { EdgeSwipe.off.insert(id) }
            .onDisappear { EdgeSwipe.off.remove(id) }
    }
}

@MainActor
enum EdgeSwipe {
    static var off: Set<UUID> = []
}

#if os(iOS)
/// iPhone: the thread and New thread pages draw their own back button and hide the navigation bar, which also turns
/// off the edge swipe back; this keeps the swipe on every pushed page but the control page.
extension UINavigationController: @retroactive UIGestureRecognizerDelegate {
    override open func viewDidLoad() {
        super.viewDidLoad()
        interactivePopGestureRecognizer?.delegate = self
    }

    public func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        guard g === interactivePopGestureRecognizer else { return true }
        let begins = viewControllers.count > 1 && EdgeSwipe.off.isEmpty
        #if DEBUG
        ChromeProbe.shared.note("swipe \(begins ? "begins" : "refused")")
        #endif
        return begins
    }
}
#endif
