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
        // On iPhone a signed-in agent's card moves up to Ready: tap it once it has.
        try await eventually("Codex says it is signed in on linux-02", 60) { self.harnessRow("codex").label.contains("Signed in on linux-02") }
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

    /// The page stays open while the worker signs in: `Client.workers` reads `machine.list` again on the worker's
    /// `computer.updated`, so the row changes without leaving the page.
    func testASignInShowsWhileThePageIsOpen() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-08", harnesses: ["claude-code", "codex"], extraEnv: ["FAKE_CODEX_SIGNED_OUT=1"])
        try await launch()
        openMachines("agents")
        see(harnessRow("codex"))
        try await eventually("Codex is not signed in on linux-08", 90) { !self.harnessRow("codex").label.contains("linux-08") }
        // The fake Codex takes this file as the device sign-in finished on the worker.
        try await broker.touch("linux-08", "codex-device-ok")
        try await eventually("the open page says Codex is signed in on linux-08", 90) {
            self.harnessRow("codex").label.contains("Signed in on linux-08")
        }
        see(el("harness-list"))
    }

    /// A worker's page says which agents are signed in on it, as the worker found.
    func testAMachinesSignedInGroup() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02", harnesses: ["claude-code", "codex"])
        try await launch()
        openMachines()
        tap("machine-card")
        machineMenu("machine-details")
        see(el("machine-signins"), 90)
        try await eventually("Codex says its subscription") { self.el("signin-codex").label.contains("Subscription") }
        XCTAssertFalse(el("sign-in").exists, "nothing signs in from the app")
        shot("MachineSignedIn")
    }

    /// A thread that waits for a worker's sign-in offers Open Sign In; it opens the sign-in, and the thread goes on once
    /// the worker is signed in.
    func testOpenSignInOnAWaitingThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Codex web")
        try await broker.coordinator(Self.codexCoordinator)
        try await broker.machine(
            "linux-08", scenario: Self.codexWorker, harnesses: ["claude-code", "codex"], extraEnv: ["FAKE_CODEX_SIGNED_OUT=1"])
        try await launch()
        openChat("Codex web")
        send("start: codex build")
        see(el("open-sign-in"), 90)
        el("open-sign-in").tap()
        see(el("open-login"))
        see(text("linux-08"))
        try await broker.touch("linux-08", "codex-device-ok")
        try await eventually("the sign-in is done and nothing waits", 90) { try await broker.approvals().isEmpty }
    }

    private static let codexCoordinator = #"""
        {"rules":[
         {"match":["chat.message","start: codex"],"steps":[
           {"mcp":"post_message","args":{"text":"On it."}},
           {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"codex"}}]},
         {"match":["chat.message"],"steps":[{"mcp":"post_message","args":{"text":"Noted."}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private static let codexWorker = #"{"rules":[{"match":["start: codex"],"steps":[{"text":"Signed in and done."}]},{"match":[""],"steps":[{"text":"Okay."}]}]}"#
}
