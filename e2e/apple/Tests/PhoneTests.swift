import XCTest

/// iPhone: Projects, Inbox, Schedules and Machines tabs; the Account sheet from the avatar; a project's panel and
/// approvals as sheets.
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
        // A project needs a computer for its coordinator: linux-01 is the only one, so the Coordinator row names it.
        let host = try await broker.machine("linux-01")
        _ = try await broker.project("Billing web", on: host)
        try await launch()
        tap("new-project-phone")
        see(el("new-project-sheet"))
        see(el("coordinator-row"))
        tap("make-repository")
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
        see(text("watch the numbers all week"), 60)
        XCTAssertFalse(el("bubble-label").exists, "the coordinator's bubble carries no name")
        see(el("coordinator-message"))
        see(el("thought"))
        see(text("Thought for"))
        keyboardAway()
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

    func testAConfirmationApprovedOnItsPageWithUndoAndTheThreadGoesOn() async throws {
        try XCTSkipIf(wide)
        _ = try await waitingThread("start: push the branch")
        openInbox()
        let row = el("inbox-question")
        see(row)
        row.tap()
        see(el("item-head"))
        see(text("git push origin main"))
        tap("approve")
        // Undo comes first: its toast stays five seconds, and two waits for what left outlast it on a slow simulator.
        tap("toast-action")
        see(el("inbox-question"))
        let pending = try await broker.approvals()
        XCTAssertEqual(pending.count, 1)

        el("inbox-question").tap()
        tap("approve")
        try await eventually("the confirmation is approved", 20) { try await broker.approvals().isEmpty }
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
        tap("toast-action")
        see(el("inbox-question"))
        el("inbox-question").tap()
        tap("item-delete")
        see(el("toast-action"))
        gone(el("item-head"))
        gone(el("inbox-question"))
        gone(el("toast-action"), 30)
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
        // The three calls are one line; it opens them under itself, a row opens in place, and Full Output pushes its page.
        let line = all("calls-line").matching(NSPredicate(format: "label CONTAINS %@", "Ran 3 steps")).firstMatch
        see(line)
        press(line)
        see(el("steps-card"))
        let wrote = all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "pay.ts")).firstMatch
        see(wrote)
        press(wrote)
        see(el("step-detail"))
        tap("step-full-output")
        see(el("call-page"))
        see(el("call-diff"))
        app.navigationBars.buttons.firstMatch.tap()
        see(el("steps-card"))
        press(line)
        gone(el("steps-card"))
        see(text("PR #486"))
        let capsule = el("thread-capsule")
        see(capsule)
        XCTAssertTrue(capsule.label.contains("/"), capsule.label)
        capsule.tap()
        see(el("plan-panel"))
        XCTAssertTrue(all("plan-step").matching(NSPredicate(format: "label CONTAINS %@", "Open the PR")).firstMatch.exists)
        // The steps hang under the capsule, which stays where it was and closes them (design system 69).
        XCTAssertTrue(capsule.isHittable, "the capsule stays while the plan is open")
        XCTAssertGreaterThan(el("plan-panel").frame.minY, capsule.frame.maxY)
        XCTAssertFalse(el("plan-close").exists)
        capsule.tap()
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
    /// Drags the text size thumb from one step to another. The slider's own adjust stopped a step short on CI and
    /// the test then ran out of its time: each step it passes moves the page under the finger.
    private func slide(_ slider: XCUIElement, from: Int, to: Int) {
        let thumb: CGFloat = 14
        let at = { (step: Int) -> XCUICoordinate in
            let x = thumb + (slider.frame.width - 2 * thumb) * CGFloat(step) / 4
            return slider.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.5)).withOffset(CGVector(dx: x, dy: 0))
        }
        at(from).press(forDuration: 0.1, thenDragTo: at(to), withVelocity: .slow, thenHoldForDuration: 0.2)
    }

    func testAccountTextSizeAndMochi() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await launch()
        openSettings()
        see(text("Dana"))
        let size = el("text-size")
        see(size)
        XCTAssertEqual(size.value as? String, "2 of 5")
        let row = el("sign-out")
        let before = row.frame.height
        slide(size, from: 1, to: 4)
        XCTAssertEqual(size.value as? String, "5 of 5")
        XCTAssertGreaterThan(row.frame.height, before)
        slide(size, from: 4, to: 1)
        XCTAssertEqual(size.value as? String, "2 of 5")
        see(el("sign-out"))
        tap("change-mochi")
        tap("account-mochi-chef")
        gone(el("account-mochi-chef"))
        tap("change-mochi")
        see(el("account-mochi-chef"))
        XCTAssertTrue(el("account-mochi-chef").isSelected, "your Mochi is the one you picked")
        tap("account-mochi-done")
        gone(el("account-mochi-chef"))
        tap("profile")
        see(text("Passkeys"))
        app.navigationBars.buttons.firstMatch.tap()
        tap("account-done")
        gone(el("settings-phone"))
    }

    func testTheMachinesTabShowsMachinesAgentsAndCredentials() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        see(el("machine-card"))
        see(text("linux-02"))
        tap("open-agents")
        tap("coordinator-row")
        see(el("hosts"))
        app.navigationBars.buttons.firstMatch.tap()
        see(el("coordinator-row"))
        tap("open-machines")
        openConnections()
        see(el("add-credential"))
    }
}

final class MachinesTests: AppCase {
    func testAddAMachineApproveItAndItShowsReady() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines()
        addMachine()
        let cmd = el("command")
        see(cmd)
        try await broker.pair(cmd.label, name: "linux-03")
        see(el("approve-machine"), 90)
        tap("approve-agents")
        see(el("approve-agents-page"))
        XCTAssertTrue(el("approve-add").isHittable, "the buttons stay through the push to Agents")
        tap("agents-back")
        see(el("approve-machine"))
        // The owner's passkey is on the stack's side: confirm there, as Face ID would.
        try await broker.stepUp()
        tap("approve-add")
        try await eventually("approved") { try await broker.machines().contains { $0["status"] as? String == "approved" } }
        see(el("machine-card"), 30)
        // The add sheet is still going away when the card shows: a tap then can land on nothing, so tap again.
        for _ in 0..<3 where !el("machine-menu").exists {
            press(el("machine-card"))
            _ = el("machine-menu").waitForExistence(timeout: 5)
        }
        machineMenu("machine-details")
        tap("details-screen")
        try await eventually("the computer's desktops", 30) { self.el("desktops-empty").exists || self.el("desktop-host").exists }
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
    func testAddAConnection() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines("credentials")
        tap("add-credential")
        XCTAssertFalse(el("type-env_var").exists)
        type("conn-name", "deploy")
        type("conn-description", "Deploys the billing web app")
        type("conn-key", "DEPLOY_TOKEN")
        type("conn-secret", "dt-test-1234")
        type("conn-hosts", "deploy.example.com")
        tap("sheet-primary")
        tap("sheet-primary")
        see(text("deploy"))
        let back = app.navigationBars.buttons["BackButton"].firstMatch
        if back.exists { back.tap() }
        see(el("credential-row"))
        try await eventually("the connection is stored") {
            try await broker.credentials().contains { $0["name"] as? String == "deploy" && $0["kind"] as? String == "connection" }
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
