import XCTest

/// iPhone: Projects, Inbox, Library and Search tabs; Settings from the avatar; sheets with detents.
final class OnboardingTests: AppCase {
    override var claims: Bool { true }

    func testClaimWithTheSetupLinkEmailCodeConnectPairAndFirstProject() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        tap("welcome-continue")
        type("email", "dana@example.com")
        tap("email-start")
        let code = try await broker.mailCode("dana@example.com")
        type("code", code)
        tap("email-finish")

        // Connect: the Claude subscription token.
        see(el("connect"))
        tap("add-claude")
        type("token", "sk-ant-oat01-test-token-0000")
        tap("sheet-primary")
        see(el("connected"))
        try await eventually("the Claude token is stored") { try await broker.credentials().contains { $0["kind"] as? String == "claude_token" } }
        tap("continue")

        // Pair: one command with its code; the machine checks in and waits for approval.
        let cmd = el("command")
        see(cmd)
        XCTAssertTrue(cmd.label.contains("install.sh"), cmd.label)
        try await broker.pair(cmd.label, name: "linux-02", scenario: Scenarios.worker)
        see(el("approve-machine"), 90)
        tap("env-dev")
        tap("approve-add")
        try await eventually("the machine is approved") { try await broker.machines().contains { $0["status"] as? String == "approved" } }
        tap("continue")

        // First project, then its chat.
        type("project-name", "Billing web")
        tap("create-project")
        see(el("composer"))
        try await eventually("onboarded") { try await broker.settings()["onboarded"] as? Bool == true }
        let names = try await broker.projectNames()
        XCTAssertEqual(names, ["Billing web"])
    }

    func testAWrongCodeIsRefused() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        tap("welcome-continue")
        type("email", "dana@example.com")
        tap("email-start")
        _ = try await broker.mailCode("dana@example.com")
        type("code", "000000")
        tap("email-finish")
        see(el("error"))
        XCTAssertFalse(el("connect").exists)
    }
}

final class SignInTests: AppCase {
    func testAnOwnerWithOnlyAPasskeySignsInWithARecoveryCode() async throws {
        try XCTSkipIf(wide)
        let codes = try await broker.recoveryCodes()
        XCTAssertEqual(codes.count, 8)
        try await launch(signedIn: false)
        tap("passkey-option")
        button("Use Recovery Code").tap()
        type("recovery-code", "wrong-code")
        tap("passkey-go")
        see(el("error"))
        let field = el("recovery-code")
        field.coordinate(withNormalizedOffset: CGVector(dx: 0.99, dy: 0.5)).tap()
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 30) + codes[0])
        tap("passkey-go")
        see(el("connect"), 30)
    }
}

final class ProjectsTests: AppCase {
    func testANewProjectKeepsTheNameYouTyped() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await launch()
        tap("new-project-phone")
        see(el("new-project-sheet"))
        type("project-name", "Zeus")
        tap("create-project")
        see(el("composer"))
        try await eventually("the project is saved as Zeus") { try await broker.projectNames().contains("Zeus") }
        let names = try await broker.projectNames()
        XCTAssertEqual(names.sorted(), ["Billing web", "Zeus"])
    }
}

final class ChatTests: AppCase {
    func testTheCoordinatorThinksAndItsReplyStreams() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.streaming)
        try await launch()
        openChat("Billing web")
        send("Plan the launch")
        see(el("activity-line"))
        see(text("Here is the plan"), 60)
        see(text("●"))
        gone(text("●"), 60)
        see(text("watch the numbers all week"))
        see(el("thought"))
        see(text("Thought for"))
        el("thought").tap()
        see(text("look at the threads"))
    }
}

final class InboxTests: AppCase {
    private func waitingThread(_ text: String) async throws -> String {
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send(text)
        see(el("approval-pointer"), 60)
        return p
    }

    func testDevApprovalApproveWithUndoAndTheThreadGoesOn() async throws {
        try XCTSkipIf(wide)
        _ = try await waitingThread("start: push the branch")
        openInbox()
        let row = el("inbox-row")
        see(row)
        see(text("git push origin main"))
        row.tap()
        see(el("approval-detail"))
        tap("approve")
        see(el("toast"))
        tap("toast-action")
        see(el("inbox-row"))
        let pending = try await broker.approvals()
        XCTAssertEqual(pending.count, 1)

        el("inbox-row").tap()
        tap("approve")
        try await eventually("the approval is decided", 20) { try await broker.approvals().isEmpty }
        tab("Projects")
        let chip = el("thread-chip")
        see(chip)
        chip.tap()
        see(text("Pushed."), 30)
    }

    func testSwipeDeniesADevRow() async throws {
        try XCTSkipIf(wide)
        _ = try await waitingThread("start: push one")
        openInbox()
        let row = el("inbox-row")
        see(row)
        row.swipeLeft()
        let deny = button("Deny")
        see(deny)
        deny.tap()
        try await eventually("denied", 20) { try await broker.approvals().isEmpty }
        gone(el("inbox-row"))
    }
}

final class ThreadTests: AppCase {
    func testChecklistToolsOutputAndResolve() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        let chip = el("thread-chip")
        see(chip, 60)
        chip.tap()
        see(text("Patched: listen to pointerup only."), 60)
        see(text("Open the PR"))
        see(el("tool"))
        see(text("PR #486"))
        tap("thread-more")
        let resolve = button("Resolve")
        see(resolve)
        resolve.tap()
        tap("thread-more")
        see(button("Reopen"))
    }
}

final class SettingsTests: AppCase {
    func testSettingsListLeadsToMachinesAgentsCredentialsAndFaceIDSaves() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.machine("linux-02")
        try await launch()
        openSettings()
        see(text("Dana"))
        tap("go-machines")
        see(el("machine-card"))
        see(text("linux-02"))
        app.navigationBars.buttons.firstMatch.tap()
        tap("go-agents")
        see(el("hosts"))
        app.navigationBars.buttons.firstMatch.tap()
        tap("go-credentials")
        see(el("credential-list"))
        app.navigationBars.buttons.firstMatch.tap()

        let faceID = el("face-id-prod")
        see(faceID)
        XCTAssertEqual(faceID.value as? String, "1")
        faceID.switches.firstMatch.exists ? faceID.switches.firstMatch.tap() : faceID.tap()
        try await eventually("approve production with Hold") { try await broker.settings()["approveProdWith"] as? String == "hold" }

        tap("profile")
        see(text("Passkeys"))
        see(el("sign-out"))
    }
}

final class MachinesTests: AppCase {
    func testAddAMachineApproveItInStagingAndItShowsReady() async throws {
        try XCTSkipIf(wide)
        try await launch()
        openSettings()
        tap("go-machines")
        tap("add-machine")
        let cmd = el("command")
        see(cmd)
        try await broker.pair(cmd.label, name: "linux-03")
        see(el("approve-machine"), 90)
        tap("env-staging")
        tap("approve-add")
        try await eventually("approved in staging") {
            try await broker.machines().contains { $0["status"] as? String == "approved" && $0["env"] as? String == "staging" }
        }
        see(el("machine-card"), 30)
        see(text("Staging"))
    }
}

final class SchedulesTests: AppCase {
    func testAScriptScheduleRunNowAndItsLog() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", hostScripts: true)
        try await launch()
        openChat("Billing web")
        tap("open-threads")
        let schedules = button("Schedules")
        see(schedules)
        schedules.tap()
        tap("new-schedule")
        type("schedule-name", "Nightly backup")
        type("schedule-what", "echo backup-ok && echo 3 files")
        tap("sheet-primary")
        see(el("schedule-row"))
        el("schedule-row").tap()
        see(el("schedule-detail"))
        see(text("echo backup-ok"))
        tap("run-now")
        let run = el("run-row")
        see(run, 60)
        see(text("Succeeded"), 60)
        run.tap()
        see(el("run-log"))
        see(text("backup-ok"))
    }
}

final class CredentialsTests: AppCase {
    func testAddAnAPIKey() async throws {
        try XCTSkipIf(wide)
        try await launch()
        openSettings()
        tap("go-credentials")
        tap("add-credential")
        tap("type-api_key")
        tap("sheet-primary")
        type("cred-name", "openrouter/api-key")
        type("cred-value", "sk-or-test-1234")
        tap("sheet-primary")
        tap("sheet-primary")
        see(el("credential-row"))
        see(text("openrouter/api-key"))
        try await eventually("the key is stored") {
            try await broker.credentials().contains { $0["name"] as? String == "openrouter/api-key" && $0["env"] as? String == "dev" }
        }
    }
}

final class AgentsTests: AppCase {
    func testAddAnAgentWithAKey() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await broker.do(["credentialSet": ["kind": "api_key", "name": "openrouter/api-key", "env": "dev", "value": "sk-or-test-1234"]])
        try await launch()
        openSettings()
        tap("go-agents")
        tap("add-agent")
        tap("harness-opencode")
        tap("sheet-primary")
        let key = button("openrouter/api-key")
        see(key)
        key.tap()
        tap("sheet-primary")
        tap("sheet-primary")
        see(el("agent-detail"), 30)
        try await eventually("the agent is saved") {
            let a = ((try await broker.do(["agentList": [:]])["agents"] as? JSON)?["agents"] as? [JSON]) ?? []
            return a.contains { $0["harness"] as? String == "opencode" }
        }
    }
}

final class SearchAndLibraryTests: AppCase {
    func testSearchFindsTheThreadAndLibraryShowsItsPR() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the totals")
        see(el("thread-chip"), 60)
        see(text("PR #486"), 60)

        tab("Library")
        see(el("library-tile"), 30)
        see(text("PR #486"))

        tab("Search")
        let field = app.searchFields.firstMatch
        see(field)
        field.tap()
        field.typeText("totals")
        see(el("search-thread"))
        el("search-thread").tap()
        see(text("Patched: listen to pointerup only."), 30)
    }
}
