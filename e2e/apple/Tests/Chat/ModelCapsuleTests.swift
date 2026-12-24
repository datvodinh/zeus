import XCTest

/// iPhone: which agent and model answer in a project's chat stands behind the message box's plus. Another agent there
/// only changes the list; a tap on one of its models makes that agent and model the coordinator's first choice.
final class ModelCapsuleTests: AppCase {
    private static let coordinator = #"{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}"#

    func testTheCoordinatorsAgentAndModelChange() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", harnesses: ["claude-code", "computer-use", "codex"])
        try await launch()
        openChat("Billing web")
        tap("composer-plus")
        tap("attach-model")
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
        tap("composer-plus")
        see(text("Fake Small"))
    }

    private func row(_ name: String) -> XCUIElement {
        all("model-row").matching(NSPredicate(format: "label BEGINSWITH %@", name)).firstMatch
    }

    private func firstHost() async throws -> JSON {
        (try await broker.settings()["coordinatorHosts"] as? [JSON])?.first ?? [:]
    }
}
