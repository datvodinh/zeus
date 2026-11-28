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

#if os(iOS)
/// iPhone: the thread and New thread pages draw their own back button and hide the navigation bar, which also turns
/// off the edge swipe back; this keeps the swipe on every pushed page.
extension UINavigationController: @retroactive UIGestureRecognizerDelegate {
    override open func viewDidLoad() {
        super.viewDidLoad()
        interactivePopGestureRecognizer?.delegate = self
    }

    public func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        g !== interactivePopGestureRecognizer || viewControllers.count > 1
    }
}
#endif
