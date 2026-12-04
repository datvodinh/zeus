import SwiftUI
import Tokens

/// The app's own mode and accent, set in Account > Appearance (design system 57). Kept on this device like Text size
/// (`AppearanceStore`); a view that reads `Theme.accent` follows the choice live.
@Observable
public final class Appearance: @unchecked Sendable {
    public static let shared = Appearance()

    public var mode: AppearanceMode {
        didSet { AppearanceStore.mode = mode }
    }

    public var accent: AccentChoice {
        didSet { AppearanceStore.accent = accent }
    }

    private init() {
        mode = AppearanceStore.mode
        accent = AppearanceStore.accent
    }
}

extension View {
    /// Full Screen and Control on its side stay dark in both modes: a desktop picture is content, and a white page
    /// around it would glare (design system 27 and 57).
    public func alwaysDark(_ on: Bool = true) -> some View {
        modifier(AlwaysDark(on: on))
    }
}

private struct AlwaysDark: ViewModifier {
    let on: Bool
    @Environment(\.colorScheme) private var scheme

    func body(content: Content) -> some View {
        content.environment(\.colorScheme, on ? .dark : scheme)
    }
}
