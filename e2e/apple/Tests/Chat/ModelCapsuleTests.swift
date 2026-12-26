import XCTest

/// iPhone: the message box is one row until you write in it. Then a second row names the model that answers, beside the
/// plus. Another agent there only changes the list; a tap on one of its models makes that agent and model the
/// coordinator's first choice.
final class ModelCapsuleTests: AppCase {
    func testTheCoordinatorsAgentAndModelChange() async throws {
        try await start()
        see(el("composer"))
        XCTAssertFalse(el("model-capsule").exists, "the box is one row before you write")
        tap("composer")
        see(el("model-capsule"))
        try await eventually("the plus and the model stand under your words") {
            let (words, plus, model) = (self.el("composer").frame, self.el("composer-plus").frame, self.el("model-capsule").frame)
            return plus.minY >= words.maxY - 1 && model.minX >= plus.maxX && abs(model.midY - plus.midY) < 3
        }
        let typing = keyboardComes()
        let small = codexSmall()
        let before = try await firstHost()
        XCTAssertEqual(before["harness"] as? String, "claude-code", "nothing is saved until a model is tapped")
        small.tap()
        try await writesOn(typing)
        try await eventually("the coordinator's first choice is Codex on the picked model") {
            let host = try await firstHost()
            return host["harness"] as? String == "codex" && host["model"] as? String == "fake-codex-small"
        }
        try await eventually("the box names the picked model") { (self.el("model-capsule").value as? String ?? "").contains("Fake Small") }
    }

    /// The page of a new thread opens with the keyboard, and asks for its model the same way.
    func testANewThreadStartsOnThePickedAgentAndModel() async throws {
        try await start()
        openOverview()
        tap("new-thread")
        see(el("new-thread-page"))
        let typing = keyboardComes()
        codexSmall().tap()
        try await writesOn(typing)
        if !typing { tap("new-thread-goal") }
        app.typeText("Check the refunds")
        XCTAssertTrue((el("model-capsule").value as? String ?? "").contains("Fake Small"))
        tap("send")
        try await eventually("the new thread is open") { self.el("thread-capsule").label.contains("Check the refunds") }
        let threads = ((try await broker.do(["threadList": ["project": billing]])["threads"] as? JSON)?["threads"] as? [JSON]) ?? []
        XCTAssertEqual(threads.compactMap { $0["harness"] as? String }, ["codex"])
        XCTAssertEqual(threads.compactMap { $0["model"] as? String }, ["fake-codex-small"])
    }

    private var billing = ""

    private func start() async throws {
        try XCTSkipIf(wide)
        billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.silent)
        try await broker.machine("linux-02", harnesses: ["claude-code", "computer-use", "codex"])
        try await launch()
        openChat("Billing web")
    }

    /// Whether this simulator shows a software keyboard.
    private func keyboardComes() -> Bool {
        guard app.keyboards.firstMatch.waitForExistence(timeout: 6) else { return false }
        skipKeyboardIntro()
        return true
    }

    /// One of Codex's models, in the sheet over the field you write in. The sheet's menu gave the keyboard back to that
    /// field, and it lay over the models.
    private func codexSmall() -> XCUIElement {
        tap("model-capsule")
        see(row("Default"), 60)
        XCTAssertEqual(el("model-agent").value as? String, "Claude Code")
        pick("model-agent", "Codex")
        let small = row("Fake Small")
        see(small, 60)
        Thread.sleep(forTimeInterval: 1)
        XCTAssertFalse(keyboardUp, "the keyboard lies over the sheet")
        return small
    }

    private func writesOn(_ typing: Bool) async throws {
        gone(el("model-popover"))
        see(el("model-capsule"))
        if typing { try await eventually("the keyboard is back where you wrote", 6) { self.keyboardUp } }
    }

    private func row(_ name: String) -> XCUIElement {
        all("model-row").matching(NSPredicate(format: "label BEGINSWITH %@", name)).firstMatch
    }

    private func firstHost() async throws -> JSON {
        (try await broker.settings()["coordinatorHosts"] as? [JSON])?.first ?? [:]
    }
}
