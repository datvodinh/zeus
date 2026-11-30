import XCTest

// The scenarios and fixtures here are JSON kept on one line.
// swiftlint:disable line_length

/// Machines › Agents on iPhone: a harness signs in once the way its CLI does, from one sheet, and its model comes from
/// the list its CLI gives.
final class AgentSignInTests: ShotCase {
    override var brokerArgs: [String] { ["-login-renew", "3s"] }

    /// The coordinator starts "start: openai …" threads on Codex; "waits" ones on linux-03, which has no sign-in of its own.
    private static let coordinator = #"""
        {"rules":[
         {"match":["chat.message","start: openai waits"],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","prefer":["linux-03"]},"harness":"codex"}}]},
         {"match":["chat.message","start: openai"],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"codex"}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    /// A Codex run that reports how much of the ChatGPT plan is used.
    private static let worker = #"""
        {"rules":[
         {"match":["start: openai busy"],"steps":[{"usage":0.42},{"text":"Done."}]},
         {"match":["start: openai"],"steps":[{"text":"Done."}]}
        ]}
        """#

    private func harnessRow(_ h: String) -> XCUIElement { el("harness-row-\(h)") }

    private func method(_ label: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'sign-in-method' AND label CONTAINS %@", label)).firstMatch
    }

    private func closeSheet() {
        tap("sign-in-close")
        gone(el("sign-in-sheet"))
    }

    func testCodexSignsInOnceFromAgentsAndPicksAModelFromTheCLIsList() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let project = try await broker.project("Payments")
        try await broker.coordinator(Self.coordinator)
        try await launch()
        openMachines("agents")
        see(el("harness-list"))
        XCTAssertFalse(el("add-agent").exists)
        for h in ["claude-code", "codex", "opencode", "grok-build", "gemini-cli", "computer-use"] { see(harnessRow(h)) }
        XCTAssertTrue(harnessRow("codex").label.contains("Not signed in"), harnessRow("codex").label)
        shot("Agents")

        // No computer yet: the sheet says so instead of starting anything.
        harnessRow("codex").tap()
        see(el("not-signed-in"))
        shot("HarnessNotSignedIn")
        tap("sign-in")
        see(method("ChatGPT"))
        XCTAssertEqual(el("sign-in-command").label, "codex login")
        shot("SignInPick")
        method("ChatGPT").tap()
        see(el("sign-in-offline"), 30)
        shot("SignInNoComputer")

        // A computer with Codex, signed out on its own: Try Again runs Codex's device sign-in there.
        try await broker.machine(
            "linux-02", scenario: Self.worker, harnesses: ["claude-code", "codex", "opencode", "computer-use"],
            extraEnv: ["FAKE_CODEX_SIGNED_OUT=1"])
        tap("sign-in-retry")
        method("ChatGPT").tap()
        let code = el("sign-in-code")
        see(code, 60)
        XCTAssertTrue(code.label.hasPrefix("FAKE-"), code.label)
        XCTAssertTrue(el("sign-in-command").label.contains("codex login --device-auth"), el("sign-in-command").label)
        see(el("copy-and-open"))
        shot("SignInCode")
        tap("copy-and-open")
        app.activate()
        see(el("sign-in-waiting"), 30)
        XCTAssertTrue(button("Open Again").exists)
        shot("SignInWaiting")
        try await broker.touch("linux-02", "codex-device-ok")
        see(el("signed-in-title"), 60)
        XCTAssertTrue(el("signed-in-title").label.contains("ChatGPT"), el("signed-in-title").label)
        shot("SignInDone")
        tap("sign-in-done")
        see(el("signed-in"), 30)

        // A run reports the plan's usage: the page shows it with the reset time.
        try await broker.chat(project, "start: openai busy")
        see(el("meter"), 90)
        XCTAssertTrue(el("meter").label.contains("42%"), el("meter").label)
        shot("HarnessSignedIn")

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

        // ChatGPT refuses the next renewal: the harness asks to sign in again, as one Inbox item.
        try await broker.touch("linux-02", "codex-renew-refused")
        see(el("signed-out"), 60)
        try await broker.machine("linux-03", scenario: Self.worker, harnesses: ["codex"], extraEnv: ["FAKE_CODEX_SIGNED_OUT=1"])
        for n in ["one", "two", "three"] { try await broker.chat(project, "start: openai waits \(n)") }
        var seen = ""
        try await eventually("three threads wait on the Codex sign-in; threads: \(seen)", 90) {
            let ts = ((try await broker.do(["threadList": ["project": project]])["threads"] as? JSON)?["threads"] as? [JSON]) ?? []
            seen = ts.map { "\($0["title"] ?? "") \($0["state"] ?? "") \($0["reason"] ?? "") \($0["signIn"] ?? "")" }.joined(separator: "; ")
            return ts.filter { $0["state"] as? String == "needs_you" && $0["signIn"] as? String == "login:codex" }.count == 3
        }
        print("THREADS: \(seen)")
        let three = app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'signed-out' AND label CONTAINS '3 threads are waiting'")).firstMatch
        see(three, 90)
        shot("HarnessSignedOut")
        tab("Inbox")
        let panel = el("inbox-sign-in")
        see(panel, 30)
        XCTAssertEqual(all("inbox-sign-in").count, 1)
        XCTAssertTrue(app.staticTexts["Codex \u{00B7} 3 threads"].exists)
        shot("InboxSignIn")
        tap("sign-in-panel-action")
        see(el("sign-in-sheet"))
        closeSheet()
    }

    func testAKeyAndTheOpenCodeProviders() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02", harnesses: ["claude-code", "opencode", "gemini-cli", "computer-use"], extraEnv: ["FAKE_SETUP_TOKEN=1"])
        try await launch()
        openMachines("agents")

        // Claude Code: its setup-token page, then the code it shows pasted back here.
        harnessRow("claude-code").tap()
        tap("sign-in")
        method("Claude subscription").tap()
        see(el("open-sign-in-page"), 60)
        XCTAssertEqual(el("sign-in-command").label, "claude setup-token")
        XCTAssertFalse(el("sign-in-continue").isEnabled)
        shot("SignInPasteBack")
        closeSheet()
        app.navigationBars.buttons["BackButton"].firstMatch.tap()

        // OpenCode: one row per provider; OpenAI asks how, ChatGPT first.
        harnessRow("opencode").tap()
        tap("sign-in")
        see(method("OpenRouter"))
        XCTAssertEqual(all("sign-in-method").count, 5)
        XCTAssertEqual(el("sign-in-command").label, "opencode auth login")
        shot("SignInProviders")
        method("OpenAI").tap()
        see(method("API key"))
        XCTAssertEqual(all("sign-in-method").count, 2)
        shot("SignInOpenAIWays")
        closeSheet()

        // Its models, by provider.
        tap("harness-model")
        let free = app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'model-row' AND label CONTAINS 'Fake Free'")).firstMatch
        see(free, 60)
        XCTAssertTrue(app.staticTexts["OpenCode"].exists)
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'OpenAI'")).firstMatch.exists)
        XCTAssertFalse(app.staticTexts["Openai"].exists)
        shot("ModelPickerProviders")
        tap("models-close")
        app.navigationBars.buttons["BackButton"].firstMatch.tap()

        // Gemini CLI takes only a key: the sheet opens on it.
        harnessRow("gemini-cli").tap()
        tap("sign-in")
        see(el("key-field"))
        XCTAssertTrue(el("sign-in-command").label.contains("GEMINI_API_KEY"), el("sign-in-command").label)
        XCTAssertFalse(el("sign-in-save").isEnabled)
        shot("SignInKeyEmpty")
        type("key-input", "AIzaTestKey00001234")
        tap("sign-in-save")
        see(el("signed-in-title"), 30)
        shot("SignInKey")
        tap("sign-in-done")
        see(el("signed-in"), 30)
        try await eventually("the key is stored") {
            try await broker.credentials().contains { $0["kind"] as? String == "api_key" && $0["provider"] as? String == "google" }
        }
    }
}

// swiftlint:enable line_length
