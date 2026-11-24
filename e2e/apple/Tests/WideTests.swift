import XCTest

/// iPad and Mac: the three-column split view with the sidebar, the inspector, and the Inbox list beside the detail.
final class WideTests: AppCase {
    func testSidebarChatThreadInspectorAndInboxApprove() async throws {
        try XCTSkipUnless(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        see(el("sidebar"))
        openChat("Billing web")
        send("start: push the branch")
        see(el("approval-pointer"), 60)
        let chip = el("thread-chip")
        see(chip)
        chip.tap()
        see(el("thread-feed"))
        see(el("thread-inspector"))

        openInbox()
        see(el("inbox-row"))
        see(el("approval-detail"))
        tap("approve")
        try await eventually("approved", 20) { try await broker.approvals().isEmpty }
    }

    func testSettingsApprovalsSaveAndRulesShow() async throws {
        try XCTSkipUnless(wide)
        try await launch()
        #if os(macOS)
        app.typeKey(",", modifierFlags: .command)
        tap("tab-approvals")
        #else
        let row = app.staticTexts["Settings"].firstMatch
        see(row)
        row.tap()
        #endif
        see(el("inbound-dev"))
        see(el("face-id-prod"))
    }

    func testMachinesGridAndDetail() async throws {
        try XCTSkipUnless(wide)
        try await broker.machine("linux-02")
        try await launch()
        let row = app.staticTexts["Machines"].firstMatch
        see(row)
        row.tap()
        see(el("machine-card"))
        el("machine-card").tap()
        see(el("machine-detail"))
        see(text("linux-02"))
    }
}
