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

/// iPhone: builds every tab once behind the background when the tabs first appear. A tab is built on its first visit,
/// which drew a few frames with no navigation bar; after this every visit draws at once.
struct WarmTabs: ViewModifier {
    @Environment(Nav.self) private var nav
    @State private var warm = false

    func body(content: Content) -> some View {
        content
            .overlay { if !warm { Theme.bg.ignoresSafeArea() } }
            .task {
                guard !warm else { return }
                let start = nav.tab
                var set = start
                for t in [PhoneTab.projects, .inbox, .schedules, .machines] where t != start {
                    guard nav.tab == set else { break }
                    nav.tab = t
                    set = t
                    try? await Task.sleep(for: .milliseconds(30))
                }
                if nav.tab == set { nav.tab = start }
                try? await Task.sleep(for: .milliseconds(30))
                warm = true
            }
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
