import XCTest

/// iPhone: the message box is one row until you write in it. Then a second row names the model that answers, beside the
/// plus. Another agent there only changes the list; a tap on one of its models makes that agent and model the
/// coordinator's first choice.
final class ModelCapsuleTests: AppCase {
    private static let coordinator = #"{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}"#

    func testTheCoordinatorsAgentAndModelChange() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", harnesses: ["claude-code", "computer-use", "codex"])
        try await launch()
        openChat("Billing web")
        see(el("composer"))
        XCTAssertFalse(el("model-capsule").exists, "the box is one row before you write")
        tap("composer")
        see(el("model-capsule"))
        try await eventually("the plus and the model stand under your words") {
            let (words, plus, model) = (self.el("composer").frame, self.el("composer-plus").frame, self.el("model-capsule").frame)
            return plus.minY >= words.maxY - 1 && model.minX >= plus.maxX && abs(model.midY - plus.midY) < 3
        }
        tap("model-capsule")
        see(row("Default"), 60)
        XCTAssertEqual(el("model-agent").value as? String, "Claude Code")

        pick("model-agent", "Codex")
        let small = row("Fake Small")
        see(small, 60)
        let before = try await firstHost()
        XCTAssertEqual(before["harness"] as? String, "claude-code", "nothing is saved until a model is tapped")
        small.tap()
        gone(el("model-popover"))
        try await eventually("the coordinator's first choice is Codex on the picked model") {
            let host = try await firstHost()
            return host["harness"] as? String == "codex" && host["model"] as? String == "fake-codex-small"
        }
        if !el("model-capsule").waitForExistence(timeout: 3) { tap("composer") }
        try await eventually("the box names the picked model") { (self.el("model-capsule").value as? String ?? "").contains("Fake Small") }
    }

    private func row(_ name: String) -> XCUIElement {
        all("model-row").matching(NSPredicate(format: "label BEGINSWITH %@", name)).firstMatch
    }

    private func firstHost() async throws -> JSON {
        (try await broker.settings()["coordinatorHosts"] as? [JSON])?.first ?? [:]
    }
}
