import DesignSystem
import SwiftUI
import Tokens

#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

/// Puts every window on the mode chosen in Account > Appearance: the system's, or always dark or light. The change
/// cross-fades in 0.2 s and nothing moves. Full Screen and Control on its side stay dark on their own (`alwaysDark`).
///
/// The window's own style is the only switch. SwiftUI's `preferredColorScheme` is not used: it pins the style on a
/// sheet that is already open, so the Account sheet would keep the old mode while the page behind it changed.
struct AppLook: ViewModifier {
    @State private var look = Appearance.shared
    @Environment(\.scenePhase) private var phase

    func body(content: Content) -> some View {
        content
            .onChange(of: look.mode, initial: true) { old, new in Self.apply(new, animated: old != new) }
            // A window made after the first pass (a second scene, a cold start) takes the mode when it comes forward.
            .onChange(of: phase) { _, _ in Self.apply(look.mode, animated: false) }
            .task { Self.apply(look.mode, animated: false) }
    }

    @MainActor
    static func apply(_ mode: AppearanceMode, animated: Bool) {
        #if os(iOS)
            let style: UIUserInterfaceStyle = mode == .system ? .unspecified : mode == .dark ? .dark : .light
            for case let scene as UIWindowScene in UIApplication.shared.connectedScenes {
                for window in scene.windows where window.overrideUserInterfaceStyle != style {
                    if animated {
                        UIView.transition(with: window, duration: 0.2, options: .transitionCrossDissolve) {
                            window.overrideUserInterfaceStyle = style
                        }
                    } else {
                        window.overrideUserInterfaceStyle = style
                    }
                }
            }
        #else
            NSApp.appearance = mode == .system ? nil : NSAppearance(named: mode == .dark ? .darkAqua : .aqua)
        #endif
    }
}
