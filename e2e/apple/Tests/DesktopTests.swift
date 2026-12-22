import XCTest

/// A computer's desktops on iPhone: the real screen turned on, watched and driven (trackpad, Full Screen, key bar),
/// then handed back; its two switches (the device key stands in for Face ID; the stack confirms taking control); and
/// New Thread from a thread's menu.
final class DesktopTests: AppCase {
    func testOpenTheRealScreenControlItAndHandBack() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let machine = try await broker.machine("studio-host", hostScreen: true)
        try await launch()
        openMachines()
        tap("machine-card")
        machineMenu("machine-screen")
        see(el("desktop-host"), 30)
        try await eventually("the app enrolled its device key for the session") { try await self.broker.authState()["deviceKey"] as? Bool == true }
        tap("host-screen")
        tap("host-continue")
        try await eventually("the real screen is on") { try await self.screen(machine)["hostOn"] as? Bool == true }
        tap("desktop-host")
        tap("desktop-open")
        let control = el("desktop-control")
        see(control, 60)
        try await eventually("the real screen is ready", 60) { control.isEnabled }
        try await broker.stepUp()
        // Watching fills the display, lying on its side, and closes back to the page.
        tap("desktop-full")
        see(el("full-screen"))
        tap("full-screen-close")
        gone(el("full-screen"))
        control.tap()
        // The way back is in the nav row, and a trackpad fills the room under the picture.
        see(el("hand-back"))
        see(el("trackpad"))
        see(el("live-frame"), 30)
        // Full Screen lays the picture on its side; Exit Full Screen stands it up again.
        tap("control-full")
        see(el("control-full-exit"))
        tap("control-full-exit")
        see(el("control-full"))
        try await eventually("you drive") { try await self.driver(machine, "host:\(machine)") == "you" }
        el("screen-input").tap()
        tap("control-keyboard")
        see(el("key-bar"))
        // The keys take the trackpad's room; the picture stays.
        gone(el("trackpad"))
        see(el("live-frame"))
        tap("key-cmd")
        see(text("You\u{2019}re in control \u{00B7} \u{2318} held"))
        app.typeText("a")
        gone(text("You\u{2019}re in control \u{00B7} \u{2318} held"))
        let edge = app.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.5))
        edge.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.9, dy: 0.5)))
        try await Task.sleep(for: .seconds(1))
        see(el("hand-back"))
        let still = try await driver(machine, "host:\(machine)")
        XCTAssertEqual(still, "you")
        tap("hand-back")
        see(el("desktop-control"))
        try await eventually("handed back") { try await self.driver(machine, "host:\(machine)") == "none" }
    }

    func testTurnOnTheRealScreenThenLetAgentsUseIt() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let machine = try await broker.machine("studio-host", hostScreen: true)
        try await launch()
        openMachines()
        tap("machine-card")
        machineMenu("machine-screen")
        see(el("desktop-host"), 30)
        see(el("real-screen"))
        XCTAssertFalse(el("agents-on-host").isEnabled)
        try await eventually("the app enrolled its device key for the session") { try await self.broker.authState()["deviceKey"] as? Bool == true }
        tap("host-screen")
        see(el("host-sheet-title"))
        tap("host-continue")
        var said = ""
        try await eventually("the real screen is on; the app said: \(said)") {
            let toast = self.el("toast")
            if toast.exists { said = ([toast.label] + toast.staticTexts.allElementsBoundByIndex.map(\.label)).joined(separator: " ") }
            return try await self.screen(machine)["hostOn"] as? Bool == true
        }
        try await eventually("agents can be allowed") { self.el("agents-on-host").isEnabled }
        tap("agents-on-host")
        tap("host-continue")
        try await eventually("agents may use it") { try await self.screen(machine)["agentsOnHost"] as? Bool == true }
        tap("desktop-host")
        tap("desktop-open")
        let control = el("desktop-control")
        see(control, 60)
        try await eventually("the real screen is ready", 60) { control.isEnabled }
        try await broker.stepUp()
        control.tap()
        see(el("hand-back"))
        try await eventually("you drive the real screen") { try await self.driver(machine, "host:\(machine)") == "you" }
        tap("hand-back")
        try await eventually("handed back") { try await self.driver(machine, "host:\(machine)") == "none" }
        backFrom("Real screen")
        tap("host-screen")
        try await eventually("turned off without the passkey") {
            let s = try await self.screen(machine)
            return s["hostOn"] as? Bool != true && s["agentsOnHost"] as? Bool != true
        }
    }

    func testNewThreadFromAThreadStartsAnOrdinaryThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        openThread(el("thread-chip"))
        see(text("Patched: listen to pointerup only."), 60)
        tap("thread-more")
        let item = button("New Thread")
        see(item)
        try await Task.sleep(for: .milliseconds(500))
        item.tap()
        type("new-thread-goal", "Check the refund flow on Safari. Use the test account.")
        see(text("Check the refund flow on Safari"))
        tap("new-thread-start")
        see(el("thread-back"), 30)
        see(text("Check the refund flow on Safari"), 30)
    }

    private func driver(_ machine: String, _ desktop: String? = nil) async throws -> String {
        let r = try await broker.do(["desktopList": ["machine": machine]])
        let list = (r["desktops"] as? [String: Any])?["desktops"] as? [[String: Any]] ?? []
        let d = desktop.map { id in list.first { $0["id"] as? String == id } } ?? list.first
        return d?["driver"] as? String ?? ""
    }

    private func screen(_ machine: String) async throws -> [String: Any] {
        try await broker.machines().first { $0["id"] as? String == machine }?["screen"] as? [String: Any] ?? [:]
    }
}
