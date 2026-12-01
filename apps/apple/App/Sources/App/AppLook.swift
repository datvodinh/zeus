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
struct AppLook: ViewModifier {
    @State private var look = Appearance.shared

    func body(content: Content) -> some View {
        content
            #if os(iOS)
                .preferredColorScheme(look.mode.scheme)
            #endif
            .onChange(of: look.mode, initial: true) { old, new in Self.apply(new, animated: old != new) }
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
