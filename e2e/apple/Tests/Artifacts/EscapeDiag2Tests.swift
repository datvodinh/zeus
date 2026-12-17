import XCTest

final class EscapeDiag2Tests: AppCase {
    override func tearDown() async throws {
        ArtifactScenarios.readPagesInTheRunner(false)
        try await super.tearDown()
    }

    func testAInAppOverview() async throws {
        try await overview(runner: false)
    }

    func testBRunnerOverview() async throws {
        try await overview(runner: true)
    }

    func testCRunnerBoardFillAfterSend() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 400
        try await openBoard(runner: true)
        send("Note one")
        tap("artifact-fill")
        see(button("Back to the Pane"))
        try await escape("C runner, fill after send")
        if button("Back to the Pane").exists {
            ArtifactScenarios.readPagesInTheRunner(false)
            try await escape("C in-app around the key, fill after send")
            ArtifactScenarios.readPagesInTheRunner(true)
        }
        try await escape("C runner, second")
    }

    func testDRunnerBoardFillTyped() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 400
        try await openBoard(runner: true)
        type("composer", "The board")
        tap("artifact-fill")
        see(button("Back to the Pane"))
        try await escape("D runner, fill with composer typed")
        if button("Back to the Pane").exists {
            ArtifactScenarios.readPagesInTheRunner(false)
            try await escape("D in-app around the key, fill with composer typed")
            ArtifactScenarios.readPagesInTheRunner(true)
        }
        try await escape("D runner, second")
    }

    private func overview(runner: Bool) async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 400
        let tag = runner ? "B runner" : "A in-app"
        ArtifactScenarios.readPagesInTheRunner(runner)
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        _ = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await launch()
        ArtifactScenarios.allowNotifications()
        openChat("Billing web")
        openOverview()
        see(el("pane"))
        try await escape("\(tag) overview untyped")
        if el("pane").exists {
            send("Note one")
            try await escape("\(tag) overview after send")
        }
        if el("pane").exists {
            type("composer", "Typed")
            try await escape("\(tag) overview composer typed")
        }
    }

    private func escape(_ when: String) async throws {
        try await Task.sleep(for: .seconds(2))
        report("\(when) before")
        app.typeKey(XCUIKeyboardKey.escape.rawValue, modifierFlags: [])
        try await Task.sleep(for: .seconds(3))
        report("\(when) after")
    }

    private func report(_ when: String) {
        print("ZEUSDIAG test \(when): filled=\(button("Back to the Pane").exists) pane=\(el("pane").exists)")
    }

    private func openBoard(runner: Bool) async throws {
        ArtifactScenarios.readPagesInTheRunner(runner)
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.worker)
        try await broker.chat(p, "start: board")
        _ = try await ArtifactScenarios.ended(broker, p, "start: board", test: self)
        try await launch()
        ArtifactScenarios.allowNotifications()
        openChat("Billing web")
        let board = all("artifact-card").matching(NSPredicate(format: "label CONTAINS %@", "Release board")).firstMatch
        see(board, 60)
        board.tap()
        see(el("pane"))
        see(el("artifact-frame"))
    }
}
