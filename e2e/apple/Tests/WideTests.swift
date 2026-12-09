import XCTest

/// iPad and Mac: the three-column split view with the sidebar, the inspector, and the one-column Inbox.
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
        see(needsYou(), 60)
        // A thread that asks shows its connector line in place of the chip.
        let chip = threadLink()
        see(chip)
        chip.tap()
        see(el("thread-feed"))
        see(el("thread-inspector"))

        openInbox()
        let row = el("inbox-question")
        see(row)
        row.tap()
        see(el("item-head"))
        tap("approve")
        try await eventually("approved", 30) { try await broker.approvals().isEmpty }
    }

    func testSettingsApprovalsSaveAndRulesShow() async throws {
        try XCTSkipUnless(wide)
        try await broker.onboarded()
        try await launch()
        #if os(macOS)
            app.typeKey(",", modifierFlags: .command)
            let tab = text("Approvals")
            see(tab)
            tab.tap()
            see(el("agent-mode"))
            see(el("workspace-inbound"))
        #else
            // The iPad has the iPhone's Account page: what agents ask before is set on the Mac only.
            openSettings()
            see(el("settings-phone"))
        #endif
    }

    func testMachinesGridAndDetail() async throws {
        try XCTSkipUnless(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        tap("side-machines")
        see(el("machine-card"))
        el("machine-card").tap()
        see(el("machine-detail"))
        see(text("linux-02"))
    }
}
