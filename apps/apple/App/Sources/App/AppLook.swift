import DesignSystem
import SwiftUI
import Tokens

#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

struct AppLook: ViewModifier {
    @State private var look = Appearance.shared
    @Environment(\.scenePhase) private var phase

    func body(content: Content) -> some View {
        content
            .onChange(of: look.mode, initial: true) { _, mode in Self.apply(mode) }
            .onChange(of: phase) { _, _ in Self.apply(look.mode) }
            .task { Self.apply(look.mode) }
    }

    @MainActor
    static func choose(_ mode: AppearanceMode, from spot: CGPoint) {
        let change = {
            Appearance.shared.mode = mode
            apply(mode)
        }
        #if os(iOS)
            let window = AppInfo.anchor
            guard let scene = window.windowScene, window.traitCollection.userInterfaceStyle != style(mode, in: scene) else { return change() }
            Ripple.open(window, from: spot, change)
        #else
            change()
        #endif
    }

    @MainActor
    private static func apply(_ mode: AppearanceMode) {
        #if os(iOS)
            let style: UIUserInterfaceStyle = mode == .system ? .unspecified : mode == .dark ? .dark : .light
            for case let scene as UIWindowScene in UIApplication.shared.connectedScenes {
                for window in scene.windows where window.overrideUserInterfaceStyle != style { window.overrideUserInterfaceStyle = style }
            }
        #else
            NSApp.appearance = mode == .system ? nil : NSAppearance(named: mode == .dark ? .darkAqua : .aqua)
        #endif
    }

    #if os(iOS)
        @MainActor
        private static func style(_ mode: AppearanceMode, in scene: UIWindowScene) -> UIUserInterfaceStyle {
            mode == .system ? scene.traitCollection.userInterfaceStyle : mode == .dark ? .dark : .light
        }
    #endif
}
