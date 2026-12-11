import XCTest

/// iPad and Mac: the desk's sidebar, a thread in the pane beside the chat, and the one-column Inbox.
final class WideTests: AppCase {
    func testSidebarChatThreadPaneAndInboxApprove() async throws {
        try XCTSkipUnless(wide)
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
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
        openThread(chip)
        see(el("pane"))
        see(el("thread-more"))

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
            // The iPad's account row opens the iPhone's Account sheet: what agents ask before is set on the Mac only.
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
