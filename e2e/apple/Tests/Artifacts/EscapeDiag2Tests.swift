import XCTest

final class EscapeDiag2Tests: AppCase {
    override func tearDown() async throws {
        ArtifactScenarios.readPagesInTheRunner(false)
        try await super.tearDown()
    }

    func testAWarm() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 400
        try await openOverviewPane(runner: false)
    }

    func testBInAppOverview() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openOverviewPane(runner: false)
        try await Task.sleep(for: .seconds(2))
        report("B in-app overview before")
        app.typeKey(XCUIKeyboardKey.escape.rawValue, modifierFlags: [])
        try await Task.sleep(for: .seconds(3))
        report("B in-app overview after")
    }

    func testCRunnerOverviewToggle() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openOverviewPane(runner: true)
        try await escape("C runner overview, key in-app")
    }

    func testDInAppLaunchBoardToggle() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await seedBoard()
        ArtifactScenarios.readPagesInTheRunner(false)
        try await launch()
        openChat("Billing web")
        let board = all("artifact-card").matching(NSPredicate(format: "label CONTAINS %@", "Release board")).firstMatch
        see(board, 60)
        board.tap()
        ArtifactScenarios.readPagesInTheRunner(true)
        see(el("pane"))
        see(el("artifact-frame"))
        try await escape("D in-app launch, board in pane, key in-app")
    }

    private func escape(_ when: String) async throws {
        try await Task.sleep(for: .seconds(2))
        report("\(when) before")
        ArtifactScenarios.press(XCUIKeyboardKey.escape.rawValue, in: app)
        try await Task.sleep(for: .seconds(3))
        report("\(when) after")
    }

    private func report(_ when: String) {
        print("ZEUSDIAG test \(when): filled=\(button("Back to the Pane").exists) pane=\(el("pane").exists)")
    }

    private func openOverviewPane(runner: Bool) async throws {
        ArtifactScenarios.readPagesInTheRunner(runner)
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        _ = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await launch()
        openChat("Billing web")
        openOverview()
        see(el("pane"))
    }

    private func seedBoard() async throws {
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.worker)
        try await broker.chat(p, "start: board")
        _ = try await ArtifactScenarios.ended(broker, p, "start: board", test: self)
    }
}
