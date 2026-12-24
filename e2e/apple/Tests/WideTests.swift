import XCTest

/// iPad and Mac: a question answered in the Inbox beside its list, the settings, and a machine beside the grid.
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
        see(el("approval-detail"))
        XCTAssertFalse(el("open-threads").exists, "the Inbox has no pane to open")
        press(option("Allow"))
        see(el("toast-action"))
        see(el("inbox-clear"))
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
            app.toolbars.buttons["Approvals"].firstMatch.tap()
        #else
            openSettings()
            tap("go-approvals")
        #endif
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
    }
}
