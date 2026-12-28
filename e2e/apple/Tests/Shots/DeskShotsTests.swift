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
        go("machines-tab-keys")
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
        go("file-folder", "From agents")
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
        go("side-chats")
        go("project-row", "Docs site")
        go("composer")
        skipKeyboardIntro()
        shot("typing-light", after: 2)
    }

    /// The bars at the top, with each part of a message under them, then the start of the chat and of a thread.
    func test6Bars() async throws {
        try await billing()
        overview()
        for step in 0..<6 {
            shot("bars\(step)", after: 2)
            pull(0.4)
        }
        for _ in 0..<8 { at(0.4, 0.25).press(forDuration: 0.02, thenDragTo: at(0.4, 0.8)) }
        shot("barsTop", after: 2)
        thread("Prepare refunds")
        for step in 0..<4 {
            shot("barsThread\(step)", after: 2)
            pull(0.85)
        }
    }

    private func pull(_ x: CGFloat) {
        at(x, 0.4).press(forDuration: 0.05, thenDragTo: at(x, 0.46), withVelocity: .slow, thenHoldForDuration: 0.3)
    }

    /// A sheet is as high as what it holds, and lower only beside the keyboard.
    func test5Sheets() async throws {
        try await billing()
        await film("sheets") {
            sheet("new-project", "newProject")
            go("side-schedules")
            sheet("new-schedule", "newSchedule")
            go("side-machines")
            go("machines-tab-machines")
            sheet("add-machine", "addMachine")
            go("machines-tab-keys")
            sheet("add-connection", "newConnection")
        }
    }

    private func sheet(_ button: String, _ board: String) {
        go(button)
        comes("sheet-close")
        skipKeyboardIntro()
        shot(board, after: 2)
        go("sheet-close")
        rest(1.5)
    }

    func test6TheDeskOnFilm() async throws {
        try await billing()
        rest(3)
        await film("places") {
            for name in ["Docs site", "Billing web"] { visits("project-row", name) }
            for place in ["side-inbox", "side-schedules", "side-machines", "side-chats"] { visits(place) }
            visits("project-row", "Data reports")
            visits("open-threads")
            for page in ["files", "schedules", "threads"] { visits("overview-\(page)") }
            visits("open-threads")
        }
        await film("typing") {
            for _ in 0..<2 {
                visits("composer")
                skipKeyboardIntro()
                keyboardAway()
                rest(1.5)
            }
            go("composer")
            app.typeText("How many people signed up?")
            go("send")
            rest(4)
            keyboardAway()
            for _ in 0..<2 { app.swipeDown() }
            rest(1)
            go("scroll-to-bottom", "", 3)
            rest(2)
        }
        go("project-row", "Billing web")
        thread("Prepare refunds")
        await film("threadSlow", slow: true) {
            go("composer")
            skipKeyboardIntro()
            rest(6)
            keyboardAway()
            rest(5)
        }
    }

    private func visits(_ id: String, _ label: String = "") {
        go(id, label)
        rest(1.5)
    }
}
