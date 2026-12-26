/// What a Debug launch from the end-to-end runs asks for (`TestHooks`, `DeskWindow`, `Push`): the look, the windows and
/// the pages the Mac's picture run opens at launch, since it may open no menu and send no key
/// (e2e/apple/mac/pictures.py), and whether the app asks to send notifications.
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

    /// `E2E_THREAD_DETAILS` "1" opens a thread's Details with the thread, since the picture run may open no menu.
    public static func threadDetails(_ env: [String: String]) -> Bool {
        env["E2E_THREAD_DETAILS"] == "1"
    }

    public static func machineDetails(_ env: [String: String]) -> Bool {
        env["E2E_MACHINE_DETAILS"] == "1"
    }

    public static func window(_ env: [String: String]) -> (width: Double, height: Double)? {
        let sides = (env["E2E_WINDOW"] ?? "").split(separator: "x").compactMap { Double($0) }
        return sides.count == 2 ? (sides[0], sides[1]) : nil
    }

    /// `E2E_CALM` "1" keeps the mascot in the pose of its mood, as Reduce Motion does: XCTest waits for every movement to
    /// end before each touch, and the mascot's never does.
    public static func calm(_ env: [String: String]) -> Bool {
        env["E2E_CALM"] == "1"
    }

    /// `E2E_NO_NOTIFICATIONS` "1" keeps the app from asking: the system's alert would take a test's next tap whenever it
    /// came up, and answering it can jam the test runner.
    public static func asksNotifications(_ env: [String: String]) -> Bool {
        env["E2E_NO_NOTIFICATIONS"] != "1"
    }
}
