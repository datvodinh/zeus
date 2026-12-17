import XCTest

final class EscapeDiag2Tests: AppCase {
    override func tearDown() async throws {
        ArtifactScenarios.readPagesInTheRunner(false)
        try await super.tearDown()
    }

    func testAWarm() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 400
        try await openBoard()
    }

    func testBPageInPane() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()
        try await escape("B page in pane")
    }

    func testCFilled() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()
        tap("artifact-fill")
        see(button("Back to the Pane"))
        try await escape("C filled")
        try await escape("C second")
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

    private func openBoard() async throws {
        ArtifactScenarios.readPagesInTheRunner(true)
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.worker)
        try await broker.chat(p, "start: board")
        _ = try await ArtifactScenarios.ended(broker, p, "start: board", test: self)
        try await launch()
        openChat("Billing web")
        let board = all("artifact-card").matching(NSPredicate(format: "label CONTAINS %@", "Release board")).firstMatch
        see(board, 60)
        board.tap()
        see(el("pane"))
        see(el("artifact-frame"))
    }
}
