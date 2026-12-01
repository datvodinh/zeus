import XCTest

/// The model capsule in the input bar (design system 59): it names the model that answers in the project chat, a tap
/// opens the model picker with the Agent row, and a tap on another agent's model makes that agent and model the
/// coordinator's first choice.
final class ModelCapsuleTests: ShotCase {
    private static let coordinator = #"{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}"#

    override func setUp() async throws {
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    func testTheCapsuleChangesTheCoordinatorsAgentAndModel() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", harnesses: ["claude-code", "computer-use", "codex"])
        try await launch(appearance: "dark")
        openChat("Billing web")
        see(el("model-capsule"), 60)
        shot("ModelCapsule")

        tap("model-capsule")
        see(el("agent-row"))
        XCTAssertEqual(el("agent-row").value as? String, "claude-code")
        see(row("Default"), 60)
        shot("ModelCapsuleSheet")

        // Another agent only changes the list; nothing is saved until a model is tapped.
        tap("agent-row")
        let codex = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Codex'")).firstMatch
        see(codex)
        codex.tap()
        let small = row("Fake Small")
        see(small, 60)
        let before = try await firstHost()
        XCTAssertEqual(before["harness"] as? String, "claude-code")
        shot("ModelCapsuleAgent")
        small.tap()

        try await eventually("the coordinator's first choice is Codex on the picked model") {
            let h = try await firstHost()
            return h["harness"] as? String == "codex" && h["model"] as? String == "fake-codex-small"
        }
        let named = NSPredicate(format: "identifier == 'model-capsule' AND value CONTAINS 'Fake Small'")
        let capsule = app.descendants(matching: .any).matching(named).firstMatch
        see(capsule, 30)
    }

    private func row(_ name: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'model-row' AND label BEGINSWITH %@", name)).firstMatch
    }

    private func firstHost() async throws -> JSON {
        let s = try await broker.do(["settingsGet": [:]])["settings"] as? JSON
        return (s?["coordinatorHosts"] as? [JSON])?.first ?? [:]
    }
}
