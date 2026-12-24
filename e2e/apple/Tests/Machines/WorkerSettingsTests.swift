import XCTest

/// A worker's settings in its Details: what you choose there reaches the worker, and its row shows what holds.
final class WorkerSettingsTests: ShotCase {
    private func applied() async throws -> JSON {
        let m = try await broker.machines().first { $0["name"] as? String == "linux-02" } ?? [:]
        return ((m["settings"] as? JSON)?["applied"] as? JSON) ?? [:]
    }

    /// The page is longer than the screen, and a tap on what is below it lands nowhere.
    private func reach(_ id: String) {
        see(el(id), 60)
        for _ in 0..<6 where !el(id).isHittable { app.swipeUp(velocity: .slow) }
        tap(id)
    }

    private func pick(_ menu: String, _ label: String) {
        reach(menu)
        let item = button(label)
        if see(item) { press(item) }
    }

    func testTheEditorTheIdleTimeAndACheckout() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02", findsTools: true)
        try await launch()
        openMachines()
        tap("machine-card")
        machineMenu("machine-details")
        pick("setting-idle-pick", "After 30 min")
        try await eventually("the worker closes idle sessions after 30 minutes") {
            (try await self.applied()["idleMinutes"] as? Int) == 30
        }

        shot("WorkerSettings")

        // The test's passkey lives in the stack, not in the simulator: the stack confirms it for the app.
        try await broker.stepUp()
        pick("setting-editor-pick", "code-server")
        try await eventually("the worker offers code-server") { (try await self.applied()["editor"] as? String) == "code-server" }

        // No runner has a repository of its own at /usr, so the worker refuses it in words of its own.
        reach("checkout-add")
        let field = app.alerts.textFields.firstMatch
        if see(field) { field.typeText("/usr/") }
        app.alerts.buttons["Continue"].firstMatch.tap()
        see(el("checkout"))
        see(button("Remove /usr"))
        shot("WorkerSettingsChosen")
        press(button("Remove /usr"))
        gone(el("checkout"))
    }
}
