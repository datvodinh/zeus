import XCTest

/// The desktop boards on iPhone (components 19 and 53): a computer's real screen watched, Full Screen and zoomed in,
/// then the Control view standing up and on its side; and the same at the largest Text size. Runs only with shots on.
final class ScreenShotsTests: ShotCase {
    override func setUp() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    func testWatchAndControlADesktop() async throws {
        try await desktop(suffix: "", textSize: nil)
    }

    func testWatchAndControlADesktopAtTheLargestTextSize() async throws {
        try await desktop(suffix: "Large", textSize: 4)
    }

    private func desktop(suffix: String, textSize: Int?) async throws {
        try await broker.onboarded()
        let machine = try await broker.machine("mac-studio", hostScreen: true)
        try await launch(textSize: textSize)
        openMachines()
        tap("machine-card")
        machineMenu("machine-screen")
        see(el("desktop-host"), 30)
        try await eventually("the app enrolled its device key for the session") { try await self.broker.authState()["deviceKey"] as? Bool == true }
        tap("host-screen")
        tap("host-continue")
        try await eventually("the real screen is on") {
            let m = try await self.broker.machines().first { $0["id"] as? String == machine }
            return (m?["screen"] as? [String: Any])?["hostOn"] as? Bool == true
        }
        tap("desktop-host")
        tap("desktop-open")
        let control = el("desktop-control")
        see(control, 60)
        try await eventually("the real screen is ready", 60) { control.isEnabled }
        try await broker.stepUp()
        see(el("live-frame"), 30)
        shot("DesktopWatch" + suffix)

        tap("desktop-full")
        see(el("full-screen"))
        shot("DesktopFull" + suffix)
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).doubleTap()
        shot("DesktopFullZoomed" + suffix)
        tap("full-screen-close")
        gone(el("full-screen"))

        control.tap()
        see(el("hand-back"))
        see(el("trackpad"))
        see(el("live-frame"), 30)
        shot("Control" + suffix)
        tap("control-keyboard")
        see(el("key-bar"))
        shot("ControlKeys" + suffix)
        tap("control-keyboard")
        tap("control-full")
        see(el("control-full-exit"))
        shot("ControlFull" + suffix)
        tap("control-full-exit")
        see(el("control-full"))
        tap("hand-back")
        see(el("desktop-control"))
    }
}
