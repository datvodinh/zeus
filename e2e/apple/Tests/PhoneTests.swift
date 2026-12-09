import XCTest

/// iPhone: Projects, Inbox, Schedules and Machines tabs; the Account sheet from the avatar; a project's panel and
/// approvals as sheets.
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

        // Agents sign in on the workers, never here: the step only says how, and Continue is there at once.
        see(el("connect"))
        XCTAssertTrue(el("connect-how").label.contains("sign each agent in on that computer"), el("connect-how").label)
        see(el("github-row"))
        XCTAssertFalse(el("connect-claude-code").exists)
        XCTAssertTrue(el("continue").isEnabled)
        try await broker.signIn("dana@example.com")
        tap("continue")

        // Pair: one command with its code; the machine checks in and waits for approval.
        let cmd = el("command")
        see(cmd)
        XCTAssertTrue(cmd.label.contains("install.sh"), cmd.label)
        try await broker.pair(cmd.label, name: "linux-02", scenario: Scenarios.worker)
        see(el("approve-machine"), 90)
        segment("Dev")
        tap("approve-agents")
        see(el("approve-agents-page"))
        XCTAssertTrue(el("approve-add").isHittable, "the buttons stay through the push to Agents")
        tap("back")
        see(el("approve-machine"))
        tap("approve-add")
        try await eventually("the machine is approved; on screen: \(screen())") { try await broker.machines().contains { $0["status"] as? String == "approved" } }
        see(el("continue"))
        XCTAssertFalse(el("command").exists, "only the computers and Continue after approval")
        tap("continue")

        // First project on one computer, then its chat.
        see(el("coordinator-row"))
        XCTAssertFalse(el("project-coordinator").exists)
        if ProcessInfo.processInfo.environment["E2E_SHOTS"] == "1" {
            try await Task.sleep(for: .seconds(1))
            let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
            a.name = "PNewProjectFirstRun"
            a.lifetime = .keepAlways
            add(a)
        }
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
        skipKeyboardIntro()
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 30) + codes[0])
        tap("passkey-go")
        see(el("connect"), 30)
    }
}

final class ProjectsTests: AppCase {
    func testANewProjectKeepsTheNameYouTyped() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        // A project needs a computer for its coordinator: with one, the Coordinator row names it.
        let host = try await broker.machine("linux-01")
        try await launch()
        tap("new-project-phone")
        see(el("new-project-sheet"))
        see(el("coordinator-row"))
        type("project-name", "Zeus")
        tap("create-project")
        see(el("composer"))
        try await eventually("the project is saved as Zeus") { try await broker.projectNames().contains("Zeus") }
        let names = try await broker.projectNames()
        XCTAssertEqual(names.sorted(), ["Billing web", "Zeus"])
        let zeus = try await broker.projectList().first { $0["name"] as? String == "Zeus" }
        XCTAssertEqual(zeus?["coordinatorMachine"] as? String, host, "the new project's coordinator runs on linux-01")
    }

    func testRowsShowTheLastMessageAndSwipeToPinAndArchive() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        _ = try await broker.project("Docs")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
        send("hello")
        see(text("Noted."), 30)
        tab("Projects")
        let billing = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", "Billing web")).firstMatch
        see(billing)
        see(text("Noted."))
        let docs = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", "Docs")).firstMatch
        docs.swipeLeft()
        tap("pin-project")
        try await eventually("Docs is pinned") { try await broker.projectList().first?["name"] as? String == "Docs" }
        billing.swipeLeft()
        tap("archive-project")
        gone(billing)
        try await eventually("Billing web is archived") { try await broker.projectList().allSatisfy { $0["name"] as? String != "Billing web" } }
    }
}

final class ChatTests: AppCase {
    func testTheCoordinatorThinksAndItsReplyStreams() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.streaming)
        try await launch()
        openChat("Billing web")
        type("composer", "Plan the launch")
        tap("send")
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
        see(needsYou(), 60)
        return p
    }

    func testAConfirmationAnsweredInTheInboxWithUndoAndTheThreadGoesOn() async throws {
        try XCTSkipIf(wide)
        _ = try await waitingThread("start: push the branch")
        openInbox()
        see(el("inbox-question"))
        see(text("git push origin main"))
        let allow = option("Allow")
        see(allow)
        allow.tap()
        see(el("question-undo"))
        tap("question-undo")
        gone(el("question-undo"))
        let pending = try await broker.approvals()
        XCTAssertEqual(pending.count, 1)

        option("Allow").tap()
        see(el("question-answered"))
        try await eventually("the confirmation is answered", 20) { try await broker.approvals().isEmpty }
        gone(el("inbox-question"), 20)
        tab("Projects")
        if !el("composer").exists { openChat("Billing web") }
        openThread(el("thread-chip"), 30)
        see(text("Pushed."), 30)
    }

    func testSwipeDeletesAQuestionWithUndoAndTheChatSaysSo() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
        send("which account for refunds?")
        see(text("Which Stripe account is canonical for refunds?"), 60)
        tab("Inbox")
        let item = el("inbox-question")
        see(item)
        swipeDelete(item)
        see(el("inbox-deleted"))
        gone(item)
        shot("InboxDeleted")
        tap("inbox-undo")
        see(el("inbox-question"))
        swipeDelete(el("inbox-question"))
        see(el("inbox-deleted"))
        gone(el("inbox-deleted"), 30)
        see(el("empty"))
        tab("Projects")
        if !el("composer").exists { openChat("Billing web") }
        see(text("Deleted in the Inbox"), 20)
    }

    /// Swipes the item left; a full swipe deletes at once, a shorter one shows Delete to tap.
    private func swipeDelete(_ item: XCUIElement) {
        item.swipeLeft(velocity: .fast)
        let button = el("delete-question")
        if button.waitForExistence(timeout: 2) { button.tap() }
    }

    func testDontAllowInTheChat() async throws {
        try XCTSkipIf(wide)
        _ = try await waitingThread("start: push one")
        let no = option("Don")
        see(no, 30)
        no.tap()
        see(el("question-undo"))
        try await eventually("not allowed", 20) { try await broker.approvals().isEmpty }
        see(el("question-answered"))
        tab("Inbox")
        see(el("empty"))
        gone(el("inbox-question"))
    }
}

final class QuestionTests: AppCase {
    func testTheCoordinatorAsksAndTheChatAnswersInOneTap() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
        send("which account for refunds?")
        see(text("Which Stripe account is canonical for refunds?"), 60)
        see(text("Recommended"))
        tab("Inbox")
        see(el("inbox-question"))
        tab("Projects")
        openChat("Billing web")
        let eu = option("acct_9Qa")
        see(eu)
        eu.tap()
        see(el("question-undo"))
        see(text("Using"), 30)
        see(text("acct_9Qa"))
        see(el("question-answered"))
    }

    func testAThreadTagOpensTheThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: tagged fix")
        let tag = app.links.matching(NSPredicate(format: "identifier BEGINSWITH %@", "thread:")).firstMatch
        see(tag, 60)
        gone(el("thread-chip"), 5)
        tag.tap()
        see(text("Okay."), 60)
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
        openThread(el("thread-chip"))
        see(text("Patched: listen to pointerup only."), 60)
        see(el("step-row"))
        see(text("PR #486"))
        let capsule = el("thread-capsule")
        see(capsule)
        XCTAssertTrue(capsule.label.contains("/"), capsule.label)
        capsule.tap()
        see(el("plan-panel"))
        XCTAssertTrue(all("plan-step").matching(NSPredicate(format: "label CONTAINS %@", "Open the PR")).firstMatch.exists)
        tap("plan-close")
        gone(el("plan-panel"))
        see(el("thread-feed"))
        tap("thread-more")
        let resolve = button("Resolve")
        see(resolve)
        resolve.tap()
        tap("thread-more")
        see(button("Reopen"))
    }
}

final class SettingsTests: AppCase {
    func testAccountSavesFaceIDAndTextSizeAndTheMachinesTabShowsMachinesAgentsAndCredentials() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.machine("linux-02")
        try await launch()
        openSettings()
        see(text("Dana"))
        let faceID = el("face-id-prod")
        see(faceID)
        XCTAssertEqual(faceID.value as? String, "1")
        faceID.switches.firstMatch.exists ? faceID.switches.firstMatch.tap() : faceID.tap()
        try await eventually("approve production without Face ID") { try await broker.settings()["approveProdWith"] as? String == "hold" }
        let size = el("text-size")
        see(size)
        XCTAssertEqual(size.value as? String, "2 of 5")
        let row = el("sign-out")
        let before = row.frame.height
        size.adjust(toNormalizedSliderPosition: 1)
        XCTAssertEqual(size.value as? String, "5 of 5")
        XCTAssertGreaterThan(row.frame.height, before)
        size.adjust(toNormalizedSliderPosition: 0.25)
        XCTAssertEqual(size.value as? String, "2 of 5")
        see(el("sign-out"))
        tap("profile")
        see(text("Passkeys"))
        app.navigationBars.buttons.firstMatch.tap()
        tap("account-done")
        gone(el("settings-phone"))

        openMachines()
        see(el("machine-card"))
        see(text("linux-02"))
        tap("open-agents")
        tap("coordinator-row")
        see(el("hosts"))
        app.navigationBars.buttons.firstMatch.tap()
        see(el("coordinator-row"))
        app.navigationBars.buttons.firstMatch.tap()
        tap("open-credentials")
        see(el("add-credential"))
    }
}

final class MachinesTests: AppCase {
    func testAddAMachineApproveItInStagingAndItShowsReady() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines()
        tap("add-machine")
        let cmd = el("command")
        see(cmd)
        try await broker.pair(cmd.label, name: "linux-03")
        see(el("approve-machine"), 90)
        segment("Staging")
        tap("approve-agents")
        see(el("approve-agents-page"))
        XCTAssertTrue(el("approve-add").isHittable, "the buttons stay through the push to Agents")
        tap("agents-back")
        see(el("approve-machine"))
        tap("approve-add")
        try await eventually("approved in staging") {
            try await broker.machines().contains { $0["status"] as? String == "approved" && $0["env"] as? String == "staging" }
        }
        see(el("machine-card"), 30)
        tap("machine-card")
        tap("machine-details")
        see(el("machine-env"))
        see(text("Staging"))
        tap("details-screen")
        see(el("desktop-sandbox"), 30)
    }
}

final class SchedulesTests: AppCase {
    func testAScriptScheduleRunNowAndItsLog() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", hostScripts: true)
        try await launch()
        tab("Schedules")
        tap("new-schedule-zero")
        see(el("new-schedule-sheet"))
        type("schedule-what", "echo backup-ok && echo 3 files")
        tap("repeat-daily")
        let advanced = el("schedule-advanced")
        let keys = app.keyboards.firstMatch
        for _ in 0..<3 where keys.exists && advanced.frame.maxY > keys.frame.minY - 20 {
            el("repeat-weekly").press(forDuration: 0.05, thenDragTo: el("schedule-what"))
        }
        tap("schedule-advanced")
        type("schedule-name", "Nightly backup")
        app.segmentedControls.buttons["Script"].firstMatch.tap()
        app.navigationBars["Advanced"].buttons.firstMatch.tap()
        tap("sheet-primary")
        see(el("schedule-detail"))
        see(text("echo backup-ok"))
        tap("run-now")
        let run = el("run-row")
        see(run, 60)
        see(text("Succeeded"), 60)
        run.tap()
        see(el("run-log"))
        see(text("backup-ok"))
        app.navigationBars.buttons.firstMatch.tap()
        tap("pause")
        see(text("Paused since"))
        for _ in 0..<3 where !el("agenda").exists {
            app.navigationBars.buttons.firstMatch.tap()
            try await Task.sleep(for: .milliseconds(800))
        }
        see(el("agenda"))
        tap("all-schedules")
        see(el("schedules-all"))
        see(el("schedule-row"))
    }
}

final class CredentialsTests: AppCase {
    func testAddAnEnvironmentVariable() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines("credentials")
        tap("add-credential")
        XCTAssertFalse(el("type-api_key").exists)
        tap("type-env_var")
        tap("sheet-primary")
        type("cred-name", "DEPLOY_TOKEN")
        type("cred-value", "dt-test-1234")
        tap("sheet-primary")
        tap("sheet-primary")
        see(text("DEPLOY_TOKEN"))
        let back = app.navigationBars.buttons["BackButton"].firstMatch
        if back.exists { back.tap() }
        see(el("credential-row"))
        try await eventually("the variable is stored") {
            try await broker.credentials().contains { $0["name"] as? String == "DEPLOY_TOKEN" && $0["kind"] as? String == "env_var" && $0["env"] as? String == "dev" }
        }
    }
}

final class SearchAndLibraryTests: AppCase {
    func testSearchFindsTheThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the totals")
        see(el("thread-chip"), 60)
        // The chat shows the thread's tag and the coordinator's note, not the thread's own words.
        see(text("start: fix the totals is done."), 90)

        tab("Projects")
        tab("Projects")
        let field = app.searchFields.firstMatch
        if !field.exists { app.swipeDown() }
        see(field)
        field.tap()
        skipKeyboardIntro()
        field.typeText("totals")
        see(el("search-thread"))
        el("search-thread").tap()
        see(text("Patched: listen to pointerup only."), 30)
    }
}
