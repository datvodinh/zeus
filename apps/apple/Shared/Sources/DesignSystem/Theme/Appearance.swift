import SwiftUI
import Tokens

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
