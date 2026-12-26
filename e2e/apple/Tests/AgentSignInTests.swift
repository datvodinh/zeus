import XCTest

/// Machines › Agents on iPhone: each agent says which machines it is signed in on, Sign In starts the machine's own
/// sign-in, and its model comes from the list its CLI gives.
final class AgentSignInTests: AppCase {
    private func agent(_ name: String) -> XCUIElement {
        all("agent-row").matching(NSPredicate(format: "label BEGINSWITH %@", name)).firstMatch
    }

    func testAgentsSayWhereTheyAreSignedInAndTheirModelIsFromTheCLIsList() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines("agents")
        for name in ["Claude Code", "Codex", "Gemini CLI", "OpenCode", "Grok Build"] { see(agent(name)) }
        XCTAssertTrue(agent("Codex").label.contains("Not on a machine yet"), agent("Codex").label)

        try await broker.machine("linux-02", harnesses: ["claude-code", "codex", "opencode", "computer-use"])
        try await eventually("Codex is on linux-02; it says \(agent("Codex").label)", 60) { self.agent("Codex").label.contains("On linux-02") }
        agent("Codex").tap()
        see(el("agent-detail"))
        let there = all("agent-machine").matching(NSPredicate(format: "label CONTAINS %@", "linux-02")).firstMatch
        see(there)
        XCTAssertFalse(el("agent-sign-in").exists)

        // The model list is what Codex's model/list says, Default first.
        tap("agent-model")
        let models = all("model-row")
        see(models.matching(NSPredicate(format: "label BEGINSWITH %@", "Fake Small")).firstMatch, 60)
        XCTAssertTrue(models.firstMatch.label.hasPrefix("Default"), models.firstMatch.label)
        models.matching(NSPredicate(format: "label BEGINSWITH %@", "Fake Small")).firstMatch.tap()
        try await eventually("Codex starts on the picked model") {
            let a = ((try await broker.do(["agentList": [:]])["agents"] as? JSON)?["agents"] as? [JSON]) ?? []
            return a.contains { $0["harness"] as? String == "codex" && $0["model"] as? String == "fake-codex-small" }
        }
        see(all("agent-model").matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", "Fake Small", "Fake Small")).firstMatch)
    }

    /// Sign In shows the machine's code in place, says so when it is confirmed, and the row changes without leaving the
    /// page: `Client.workers` reads `machine.list` again on the machine's `computer.updated`.
    func testSignInShowsTheCodeAndSaysWhenItIsDone() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-08", harnesses: ["claude-code", "codex"], extraEnv: ["FAKE_CODEX_SIGNED_OUT=1"])
        try await launch()
        openMachines("agents")
        try await eventually("Codex is signed out; it says \(agent("Codex").label)", 90) { self.agent("Codex").label.contains("Not signed in") }
        agent("Codex").tap()
        tap("agent-sign-in")
        see(el("sign-in-sheet"))
        see(el("sign-in-code"), 60)
        XCTAssertTrue(el("sign-in-code").label.hasPrefix("FAKE-"), el("sign-in-code").label)
        // The fake Codex takes this file as the device sign-in finished on the machine.
        try await broker.touch("linux-08", "codex-device-ok")
        see(el("sign-in-done"), 90)
        tap("sign-in-finished")
        see(all("agent-machine").matching(NSPredicate(format: "label CONTAINS %@", "linux-08")).firstMatch, 90)
        XCTAssertFalse(el("agent-sign-in").exists)
    }

    /// A machine's page says which agents are signed in on it, as the machine found.
    func testAMachinesAgents() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02", harnesses: ["claude-code", "codex"])
        try await launch()
        openMachines()
        tap("machine-card")
        tap("machine-agents")
        see(el("machine-signins"))
        try await eventually("Codex is signed in; it says \(el("signin-codex").label)", 90) {
            self.el("signin-codex").label.contains("Signed in")
        }
    }

    /// A thread that waits for a machine's sign-in offers Sign In; it opens the sign-in in the Inbox, also after its card
    /// there was closed, and nothing waits once the machine is signed in.
    func testSignInOnAWaitingThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Codex web")
        try await broker.coordinator(Self.codexCoordinator)
        try await broker.machine(
            "linux-08", scenario: Self.codexWorker, harnesses: ["claude-code", "codex"], extraEnv: ["FAKE_CODEX_SIGNED_OUT=1"])
        try await launch()
        openChat("Codex web")
        send("start: codex build")
        openThread(threadLink())
        see(el("open-sign-in"), 90)
        tap("open-sign-in")
        see(el("open-login"))
        see(text("linux-08"))

        // Closed for good once Undo is gone: from then on Sign In has to ask for a new code. The tab kept its thread.
        tap("sign-in-close")
        see(el("inbox-clear"))
        gone(el("toast-action"), 30)
        tab("Projects")
        tap("open-sign-in")
        see(el("open-login"), 60)
        see(text("linux-08"))
        try await broker.touch("linux-08", "codex-device-ok")
        see(el("inbox-clear"), 90)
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
