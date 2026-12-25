import XCTest

/// The design's iPad screens, on its side and upright, in the pictures' workspace (`Broker.world`).
final class DeskShotsTests: WorldCase {
    override func setUp() async throws {
        try XCTSkipUnless(wide)
        try await super.setUp()
        landscape()
    }

    private func overview(_ tab: String = "threads") {
        for _ in 0..<4 where !one("overview").exists && one("pane-back").exists { go("pane-back") }
        if !one("overview").exists { go("open-threads") }
        go("overview-\(tab)")
    }

    private func thread(_ title: String) {
        overview()
        go("thread-card", title)
        comes("thread-feed")
    }

    private func billing(_ look: String = "dark") async throws {
        try await launch(appearance: look)
        comes("project-row", "", 60)
        go("project-row", "Billing web")
    }

    func test1ChatAndPane() async throws {
        try await billing()
        shot("chat", after: 3)
        overview()
        shot("threads", after: 2)
        thread("Prepare refunds")
        shot("thread", after: 2)
        go("thread-capsule")
        shot("plan")
        go("plan-close")
        thread("Check the checkout screen")
        shot("threadScreen", after: 2)
        thread("Match the receipts")
        shot("threadFailed", after: 2)
        go("pane-back")
        turn("new-thread", to: "new-thread-page")
        shot("newThread", after: 2)
        go("pane-back")
        go("project-name-capsule")
        shot("projectSettings", after: 2)
        outside()
        turn("side-search", to: "palette-field")
        shot("palette")
        if one("palette-field").exists {
            app.typeText("refund")
            shot("paletteFound", after: 2)
        }
    }

    func test2InboxAgendaAndMachines() async throws {
        try await launch()
        comes("project-row", "", 60)
        go("side-inbox")
        shot("inbox", after: 2)
        go("side-schedules")
        shot("agenda", after: 2)
        if go("agenda-row", "Nightly backup") { shot("schedule", after: 2) }
        go("side-machines")
        go("machines-tab-machines")
        shot("machines", after: 3)
        if go("machine-card", "mac-studio") { shot("machine", after: 2) }
        go("machines-tab-agents")
        if go("agent-row", "Claude") { shot("agents", after: 2) }
        if go("agent-row", "Codex"), go("agent-sign-in") {
            comes("sign-in-code")
            shot("signIn", after: 2)
            outside()
        }
        go("machines-tab-connections")
        shot("connections")
        go("side-account")
        shot("settings", after: 2)
        go("go-appearance")
        shot("settingsAppearance", after: 2)
    }

    func test3Upright() async throws {
        #if os(iOS)
            XCUIDevice.shared.orientation = .portrait
        #endif
        try await billing("light")
        shot("upright-light", after: 3)
        go("open-threads")
        shot("uprightPane-light", after: 2)
        go("show-sidebar")
        shot("uprightBoth-light", after: 2)
    }

    /// The pane at its wide size, the same page over the whole screen, and the sidebar put away.
    func test4WideFullAndHidden() async throws {
        try await billing("light")
        overview("files")
        shot("files-light", after: 2)
        go("file-folder", "Outputs")
        shot("folder-light")
        if go("file-row", "refund-plan") {
            shot("file-light", after: 3)
            if go("file-window") {
                shot("fileFull-light", after: 3)
                go("page-close")
            }
        }
        thread("Rename the pay button")
        if go("pull-row") { shot("change-light", after: 3) }
        go("open-threads")
        go("hide-sidebar")
        shot("hidden-light", after: 2)
        go("open-threads")
        shot("hiddenPane-light", after: 2)
        go("show-sidebar")
        go("side-inbox")
        shot("inbox-light", after: 2)
        go("project-row", "Docs site")
        go("composer")
        skipKeyboardIntro()
        shot("typing-light", after: 2)
    }
}
