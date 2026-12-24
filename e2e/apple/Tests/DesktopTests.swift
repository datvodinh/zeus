import XCTest

/// A machine's own screen on iPhone: turned on with the passkey (the device key stands in for Face ID), watched and
/// driven (trackpad, full screen, keys), then handed back; its two switches; and New Thread from a thread's menu.
final class DesktopTests: AppCase {
    func testTurnOnTheRealScreenControlItAndHandBack() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let machine = try await broker.machine("studio-host", hostScreen: true)
        try await launch()
        openMachines()
        tap("machine-card")
        try await deviceKey()
        tap("machine-screen")
        see(el("desktop-page"))
        tap("desktop-turn-on")
        see(el("host-sheet"))
        tap("host-continue")
        try await eventually("the real screen is on") { try await self.screen(machine)["hostOn"] as? Bool == true }
        gone(el("host-sheet"))
        try await eventually("the screen can be opened") { self.el("desktop-open").exists || self.el("desktop-control").exists }
        if el("desktop-open").exists { tap("desktop-open") }
        let control = el("desktop-control")
        see(control, 60)
        try await eventually("the real screen is ready", 60) { control.isEnabled }
        control.tap()

        // The way back stands under the picture, and the page is a trackpad.
        see(el("hand-back"))
        see(el("trackpad"))
        see(el("live-frame"), 30)
        XCTAssertEqual(el("control-status").label, "You have control")
        try await eventually("you drive") { try await self.driver(machine) == "you" }

        // Full Screen lays the picture on its side; Leave Full Screen stands it up again.
        tap("control-more")
        tap("control-full")
        try await eventually("the screen lies on its side") { self.lies }
        tap("control-more")
        tap("control-full")
        try await eventually("the page stands again") { !self.lies }

        // A held key goes with the next one.
        tap("control-keyboard")
        see(el("key-bar"))
        tap("key-cmd")
        try await eventually("Command is held") { self.el("key-cmd").isSelected }
        app.typeText("a")
        try await eventually("Command is let go") { !self.el("key-cmd").isSelected }
        tap("control-keyboard")
        gone(el("key-bar"))

        // While you drive, a swipe from the edge is the screen's, not the way back.
        at(0, 0.5).press(forDuration: 0.05, thenDragTo: at(0.9, 0.5))
        try await Task.sleep(for: .seconds(1))
        see(el("hand-back"))
        let still = try await driver(machine)
        XCTAssertEqual(still, "you")
        tap("hand-back")
        see(el("desktop-control"))
        try await eventually("handed back") { try await self.driver(machine) == "none" }
    }

    func testTheTwoSwitchesOfItsOwnScreen() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let machine = try await broker.machine("studio-host", hostScreen: true)
        try await launch()
        openMachines()
        tap("machine-card")
        try await deviceKey()
        see(el("host-screen"))
        XCTAssertFalse(el("agents-on-host").isEnabled)
        flip(el("host-screen"))
        tap("host-continue")
        try await eventually("the real screen is on") { try await self.screen(machine)["hostOn"] as? Bool == true }
        try await eventually("agents can be allowed") { self.el("agents-on-host").isEnabled }
        flip(el("agents-on-host"))
        tap("host-continue")
        try await eventually("agents may use it") { try await self.screen(machine)["agentsOnHost"] as? Bool == true }
        gone(el("host-sheet"))
        flip(el("host-screen"))
        try await eventually("turned off without the passkey") {
            let s = try await self.screen(machine)
            return s["hostOn"] as? Bool != true && s["agentsOnHost"] as? Bool != true
        }
        XCTAssertFalse(el("host-sheet").exists)
    }

    func testNewThreadFromAThreadStartsAnOrdinaryThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        openThread(threadLink())
        see(text("Patched: listen to pointerup only."), 60)
        tap("thread-more")
        tap("new-thread")
        see(el("new-thread-sheet"))
        type("new-thread-goal", "Check the refund flow on Safari. Use the test account.")
        XCTAssertEqual(el("new-thread-title").value as? String, "Check the refund flow on Safari", "its title is its first sentence")
        tap("sheet-primary")
        gone(el("new-thread-sheet"))
        try await eventually("the new thread is open; the bar says \(el("thread-capsule").label)") {
            self.el("thread-capsule").label.contains("Check the refund flow on Safari")
        }
        see(text("Patched: listen to pointerup only."), 60)
    }

    private var lies: Bool {
        let size = app.windows.firstMatch.frame
        return size.width > size.height
    }

    private func at(_ x: CGFloat, _ y: CGFloat) -> XCUICoordinate { app.coordinate(withNormalizedOffset: CGVector(dx: x, dy: y)) }

    private func driver(_ machine: String) async throws -> String {
        let r = try await broker.do(["desktopList": ["machine": machine]])
        let list = (r["desktops"] as? [String: Any])?["desktops"] as? [[String: Any]] ?? []
        return list.first { $0["id"] as? String == "host:\(machine)" }?["driver"] as? String ?? ""
    }

    private func screen(_ machine: String) async throws -> [String: Any] {
        try await broker.machines().first { $0["id"] as? String == machine }?["screen"] as? [String: Any] ?? [:]
    }
}
