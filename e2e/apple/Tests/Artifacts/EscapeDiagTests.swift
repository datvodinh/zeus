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
        try await openBoard()
    }

    func testEComposerPane() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()
        focusComposer()
        try await escape("E composer, page in pane")
    }

    func testFComposerFill() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()
        focusComposer()
        tap("artifact-fill")
        see(button("Back to the Pane"))
        try await escape("F composer, filled, escape 1")
        try await escape("F composer, escape 2")
    }

    func testGPageFill() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()
        tap("artifact-fill")
        see(button("Back to the Pane"))
        try await Task.sleep(for: .seconds(2))
        app.webViews.matching(identifier: "artifact-frame").firstMatch.tap()
        try await escape("G page tapped, filled, escape 1")
        try await escape("G page tapped, escape 2")
    }

    func testHComposerThenPage() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()
        focusComposer()
        app.webViews.matching(identifier: "artifact-frame").firstMatch.tap()
        try await escape("H composer then page tapped, page in pane")
    }

    private func focusComposer() {
        let c = el("composer")
        see(c)
        c.tap()
        for _ in 0..<4 where !((c.value(forKey: "hasKeyboardFocus") as? Bool) ?? false) {
            Thread.sleep(forTimeInterval: 1)
            if !((c.value(forKey: "hasKeyboardFocus") as? Bool) ?? false) { c.tap() }
        }
        print("ZEUSDIAG test composer focus=\((c.value(forKey: "hasKeyboardFocus") as? Bool) ?? false)")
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

    private func openBoard() async throws {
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
