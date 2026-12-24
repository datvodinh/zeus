import XCTest

/// A machine's settings in its Details: what you choose there reaches the machine, and its row shows what holds.
final class WorkerSettingsTests: AppCase {
    func testTheEditorTheIdleTimeAndACheckout() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02", findsTools: true)
        try await launch()
        openMachines()
        tap("machine-card")
        try await deviceKey()
        machineMenu("machine-details")

        reach("setting-idle-pick")
        pick("setting-idle-pick", "After 30 min")
        try await eventually("the machine closes idle sessions after 30 minutes") { (try await self.applied()["idleMinutes"] as? Int) == 30 }

        // An editor is a terminal there, so turning it on asks for the passkey.
        pick("setting-editor-pick", "code-server")
        see(el("editor-on-sheet"))
        tap("editor-on-continue")
        try await eventually("the machine offers code-server") { (try await self.applied()["editor"] as? String) == "code-server" }
        gone(el("editor-on-sheet"))
        try await eventually("its row says so") { self.el("setting-editor-pick").value as? String == "code-server" }

        // No runner has a repository of its own at /usr, so the machine refuses it in words of its own.
        reach("checkout-add")
        tap("checkout-add")
        see(el("checkout-sheet"))
        XCTAssertFalse(el("checkout-continue").isEnabled, "nothing to add yet")
        type("checkout-path", "/usr/")
        tap("checkout-continue")
        gone(el("checkout-sheet"))
        let remove = button("Remove /usr")
        see(remove)
        press(remove)
        gone(remove)
    }

    private func applied() async throws -> JSON {
        let m = try await broker.machines().first { $0["name"] as? String == "linux-02" } ?? [:]
        return ((m["settings"] as? JSON)?["applied"] as? JSON) ?? [:]
    }

    /// The page is longer than the screen.
    private func reach(_ id: String) {
        see(el(id), 60)
        for _ in 0..<6 where !el(id).isHittable { app.swipeUp(velocity: .slow) }
    }
}
