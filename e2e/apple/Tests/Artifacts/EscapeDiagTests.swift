import XCTest

final class EscapeDiagTests: AppCase {
    override func setUp() async throws {
        try await super.setUp()
        ArtifactScenarios.readPagesInTheRunner(true)
    }

    override func tearDown() async throws {
        ArtifactScenarios.readPagesInTheRunner(false)
        try await super.tearDown()
    }

    func testAWarm() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard(focus: false)
    }

    func testBNoFocus() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await escapes(focus: false)
    }

    func testCFocus() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await escapes(focus: true)
    }

    func testDPane() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard(focus: false)
        try await Task.sleep(for: .seconds(4))
        report("pane before escape")
        app.typeKey(XCUIKeyboardKey.escape.rawValue, modifierFlags: [])
        try await Task.sleep(for: .seconds(4))
        report("pane after escape")
    }

    private func escapes(focus: Bool) async throws {
        try await openBoard(focus: focus)
        tap("artifact-fill")
        see(button("Back to the Pane"))
        try await Task.sleep(for: .seconds(4))
        report("focus=\(focus) before escape 1")
        app.typeKey(XCUIKeyboardKey.escape.rawValue, modifierFlags: [])
        try await Task.sleep(for: .seconds(4))
        report("focus=\(focus) after escape 1")
        app.typeKey(XCUIKeyboardKey.escape.rawValue, modifierFlags: [])
        try await Task.sleep(for: .seconds(4))
        report("focus=\(focus) after escape 2")
    }

    private func report(_ when: String) {
        print("ZEUSDIAG test \(when): filled=\(button("Back to the Pane").exists) pane=\(el("pane").exists)")
    }

    private func openBoard(focus: Bool) async throws {
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.worker)
        try await broker.chat(p, "start: board")
        _ = try await ArtifactScenarios.ended(broker, p, "start: board", test: self)
        try await launch(env: ["E2E_DIAG_FOCUS": focus ? "1" : "0"])
        openChat("Billing web")
        let board = all("artifact-card").matching(NSPredicate(format: "label CONTAINS %@", "Release board")).firstMatch
        see(board, 60)
        board.tap()
        see(el("pane"))
        see(el("artifact-frame"))
    }
}
