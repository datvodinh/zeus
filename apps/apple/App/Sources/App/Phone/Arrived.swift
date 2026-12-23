import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// Whether a page is fully in place: not while it slides in or is under another. A field that takes the keyboard
/// before that ends up under it.
struct Arrived: ViewModifier {
    @Binding var here: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            content.background(Watcher { here = $0 }.frame(width: 0, height: 0).accessibilityHidden(true))
        #else
            content.onAppear { here = true }.onDisappear { here = false }
        #endif
    }

    #if os(iOS)
        private struct Watcher: UIViewControllerRepresentable {
            let told: (Bool) -> Void

            func makeUIViewController(context: Context) -> Page { Page(told: told) }

            func updateUIViewController(_ v: Page, context: Context) { v.told = told }
        }

        private final class Page: UIViewController {
            var told: (Bool) -> Void

            init(told: @escaping (Bool) -> Void) {
                self.told = told
                super.init(nibName: nil, bundle: nil)
            }

            required init?(coder: NSCoder) { nil }

            override func viewDidAppear(_ animated: Bool) {
                super.viewDidAppear(animated)
                told(true)
            }

            override func viewWillDisappear(_ animated: Bool) {
                super.viewWillDisappear(animated)
                told(false)
            }
        }
    #endif
}
