import XCTest

/// Machines › Agents on iPhone: each harness says which workers it is signed in on, nothing signs in or out from the
/// app, and its model comes from the list its CLI gives.
final class AgentSignInTests: ShotCase {
    private func harnessRow(_ h: String) -> XCUIElement { el("harness-row-\(h)") }

    func testAgentsSayWhereTheyAreSignedInAndPickAModelFromTheCLIsList() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines("agents")
        see(el("harness-list"))
        XCTAssertFalse(el("add-agent").exists)
        for h in ["claude-code", "codex", "opencode", "grok-build", "gemini-cli", "computer-use"] { see(harnessRow(h)) }
        // No worker yet, so no worker says Codex is signed in.
        XCTAssertTrue(harnessRow("codex").label.contains("Not signed in on any worker yet"), harnessRow("codex").label)
        shot("Agents")

        // The page of one harness: where it is signed in, and no way to sign in or out from here.
        try await broker.machine("linux-02", harnesses: ["claude-code", "codex", "opencode", "computer-use"])
        harnessRow("codex").tap()
        see(el("agent-signed-in"))
        XCTAssertTrue(el("agent-signed-in").label.localizedCaseInsensitiveContains("signed in"), el("agent-signed-in").label)
        XCTAssertFalse(el("sign-in").exists)
        XCTAssertFalse(el("sign-out-harness").exists)
        shot("Harness")

        // The model list is what Codex's model/list says, Default first.
        tap("harness-model")
        let small = app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'model-row' AND label CONTAINS 'Fake Small'")).firstMatch
        see(small, 60)
        see(app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'model-row' AND label BEGINSWITH 'Default'")).firstMatch)
        shot("ModelPicker")
        small.tap()
        try await eventually("Codex starts on the picked model") {
            let a = ((try await broker.do(["agentList": [:]])["agents"] as? JSON)?["agents"] as? [JSON]) ?? []
            return a.contains { $0["harness"] as? String == "codex" && $0["model"] as? String == "fake-codex-small" }
        }
        see(app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'harness-model' AND label CONTAINS 'Fake Small'")).firstMatch)
    }
}
