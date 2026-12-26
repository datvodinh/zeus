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
