import XCTest

/// The design's iPad screens, on its side and upright, in the pictures' workspace (`Broker.world`).
final class DeskShotsTests: WorldCase {
    override func setUp() async throws {
        try XCTSkipUnless(wide)
        try await super.setUp()
        landscape()
    }

    private func pane(_ thread: String) {
        if !one("overview").exists {
            if one("pane-back").exists { go("pane-back") } else { go("open-threads") }
        }
        go("thread-card", thread)
        comes("thread-feed")
    }

    func test1ChatAndPane() async throws {
        try await launch()
        comes("project-row", "", 60)
        go("project-row", "Billing web")
        shot("chat", after: 3)
        if !one("overview").exists { go("open-threads") }
        shot("threads", after: 2)
        pane("Prepare refunds")
        shot("thread", after: 2)
        go("thread-capsule")
        shot("plan")
        go("plan-close")
        go("project-name-capsule")
        shot("projectSettings", after: 2)
        outside()
        go("side-search")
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
        shot("agents", after: 2)
        go("machines-tab-connections")
        shot("connections")
        go("side-account")
        shot("settings", after: 2)
    }

    func test3Upright() async throws {
        #if os(iOS)
            XCUIDevice.shared.orientation = .portrait
        #endif
        try await launch(appearance: "light")
        comes("project-row", "", 60)
        go("project-row", "Billing web")
        shot("upright-light", after: 3)
        go("open-threads")
        shot("uprightPane-light", after: 2)
    }
}
