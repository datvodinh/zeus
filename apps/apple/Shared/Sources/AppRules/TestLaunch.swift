/// What a Debug launch from the end-to-end runs asks for (`TestHooks`, `MacWindow`): the look, and the windows the
/// Mac's picture run opens at launch, since it may open no menu and send no key (e2e/apple/mac_pictures.py).
public enum TestLaunch {
    /// The app's three looks, named as `AppearanceMode` names them.
    public enum Look: String, CaseIterable, Sendable {
        case system, dark, light
    }

    /// A window opened at launch, and the launch setting that asks for it with "1".
    public enum Window: String, CaseIterable, Sendable {
        case settings = "E2E_SETTINGS"
        case menuBar = "E2E_MENU_BAR_WINDOW"
    }

    /// `E2E_APPEARANCE` names the look. "keep" leaves what the last launch chose (nil); missing or unknown is dark,
    /// the look the design review compares first.
    public static func look(_ env: [String: String]) -> Look? {
        let asked = env["E2E_APPEARANCE"] ?? ""
        if asked == "keep" { return nil }
        return Look(rawValue: asked) ?? .dark
    }

    /// The windows to open, in a fixed order whatever order the settings came in.
    public static func windows(_ env: [String: String]) -> [Window] {
        Window.allCases.filter { env[$0.rawValue] == "1" }
    }
}
