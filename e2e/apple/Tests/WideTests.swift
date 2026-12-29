import XCTest

/// iPad and Mac: a question answered in the Inbox beside its list, the settings, a machine beside the grid, and a
/// sheet as high as what it holds.
final class WideTests: AppCase {
    func testAStepAllowedInTheInbox() async throws {
        try XCTSkipUnless(wide)
        landscape()
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: push the branch")
        see(asking(), 60)
        see(el("inbox-badge"))

        openInbox()
        see(el("inbox-row"))
        XCTAssertTrue(el("inbox-row").label.contains("git push origin main"), "the row has the command")
        see(el("approval-detail"))
        XCTAssertFalse(el("open-threads").exists, "the Inbox has no pane to open")
        press(option("Allow"))
        see(el("toast-action"))
        see(el("inbox-clear"))
        // The list goes away with its name, which the page then has in its bar. The list's mark stays, as all that is hidden.
        gone(all("side-title").matching(NSPredicate(format: "label == 'Inbox'")).firstMatch)
        XCTAssertEqual(el("title").label, "Inbox")
        try await eventually("allowed", 30) { try await broker.approvals().isEmpty }
        gone(el("inbox-badge"))
    }

    func testSettingsApprovalsSave() async throws {
        try XCTSkipUnless(wide)
        landscape()
        try await broker.onboarded()
        try await launch()
        #if os(macOS)
            app.typeKey(",", modifierFlags: .command)
        #else
            openSettings()
        #endif
        tap("go-approvals")
        see(el("agent-mode"))
        tap("mode-ask_every")
        try await eventually("Ask every time is kept") { try await broker.settings()["agentMode"] as? String == "ask_every" }
        see(el("workspace-inbound"))
    }

    func testMachinesGridAndDetail() async throws {
        try XCTSkipUnless(wide)
        landscape()
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        see(el("machine-card"))
        tap("machine-card")
        see(el("pane"))
        see(el("machine-detail"))
        see(el("machine-card"))

        tap("add-machine")
        _ = try await pairCommand()
        try await eventually("a sheet shows what it holds over its buttons") {
            self.el("command").isHittable && self.el("command").frame.maxY < self.el("copy-command").frame.minY
        }
        tap("sheet-close")
        gone(el("add-machine-sheet"))
    }
}
