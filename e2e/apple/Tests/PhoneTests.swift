import XCTest

/// iPhone: signing in, the tab pages, a chat and its question, a thread, the Inbox, your page and search.
final class SignInTests: AppCase {
    override var mail: Bool { false }

    func testAnOwnerWithOnlyAPasskeySignsInWithARecoveryCode() async throws {
        try XCTSkipIf(wide)
        let codes = try await broker.recoveryCodes()
        XCTAssertEqual(codes.count, 8)
        try await launch(signedIn: false)
        see(el("signin"))
        tap("use-recovery-code")
        type("recovery-code", "wrong-code")
        tap("recovery-go")
        see(el("recovery-error"))
        let field = el("recovery-code")
        field.coordinate(withNormalizedOffset: CGVector(dx: 0.99, dy: 0.5)).tap()
        skipKeyboardIntro()
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 30) + codes[0])
        tap("recovery-go")
        see(el("pair"), 30)
    }
}

final class ProjectsTests: AppCase {
    func testANewProjectKeepsTheNameYouTyped() async throws {
        try XCTSkipIf(wide)
        // A project needs a machine for its coordinator: linux-01 is the only one, so the row names it.
        let host = try await broker.machine("linux-01")
        _ = try await broker.project("Billing web", on: host)
        try await launch()
        tap("new-project-phone")
        see(el("new-project-sheet"))
        see(el("coordinator-row"))
        type("project-name", "Zeus")
        try await startProject()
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
        let billing = projectRow("Billing web")
        see(billing)
        try await eventually("the row shows the answer; it says \(billing.label)") { billing.label.contains("Noted.") }
        projectRow("Docs").swipeLeft()
        tap("pin-project")
        try await eventually("Docs is pinned") { try await broker.projectList().first?["name"] as? String == "Docs" }
        billing.swipeLeft()
        tap("archive-project")
        gone(billing)
        try await eventually("Billing web is archived") { try await broker.projectList().allSatisfy { $0["name"] as? String != "Billing web" } }
    }
}

final class ChatTests: AppCase {
    func testTheLastLineSaysWhatTheCoordinatorDoesAndLeavesWithTheReply() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.streaming)
        try await launch()
        openChat("Billing web")
        type("composer", "Plan the launch")
        tap("send")
        see(all("tail").matching(NSPredicate(format: "label CONTAINS %@", "Thinking")).firstMatch)
        see(text("Here is the plan"), 60)
        see(text("watch the numbers all week"), 60)
        see(el("coordinator-message"))
        XCTAssertFalse(text("look at the threads first").exists, "what it thinks stays out of the chat")
        gone(el("tail"))
    }
}

final class InboxTests: AppCase {
    /// A thread that asks before it runs a command; its question stands in the chat.
    private func waitingThread(_ words: String) async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send(words)
        see(asking(), 60)
    }

    func testAStepAllowedInTheInboxWithUndoAndTheThreadGoesOn() async throws {
        try XCTSkipIf(wide)
        try await waitingThread("start: push the branch")
        openInbox()
        see(el("approval-detail"))
        see(text("git push origin main"))
        see(option("Allow"))
        press(option("Allow"))
        tap("toast-action")
        see(option("Allow"))
        let pending = try await broker.approvals()
        XCTAssertEqual(pending.count, 1, "Undo keeps the question open")

        press(option("Allow"))
        see(el("inbox-clear"))
        try await eventually("the step is allowed") { try await broker.approvals().isEmpty }
        tab("Projects")
        openChat("Billing web")
        openThread(el("thread-chip"), 30)
        see(text("Pushed."), 30)
    }

    func testDeletingAQuestionWithUndoAndTheChatSaysSo() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
        send("which account for refunds?")
        see(asking(), 60)
        openInbox()
        see(el("approval-detail"))
        swipeDelete(el("approval-detail"))
        tap("toast-action")
        see(el("approval-detail"))
        el("item-title").press(forDuration: 1.2)
        tap("hold-delete-inbox")
        see(el("toast-action"))
        see(el("inbox-clear"))
        gone(el("toast-action"), 30)
        tab("Projects")
        openChat("Billing web")
        see(el("question-closed"), 20)
        XCTAssertTrue(el("question-closed").label.contains("Deleted in the Inbox"), el("question-closed").label)
    }

    /// Swipes the item left; a full swipe deletes at once, a shorter one shows Delete to tap.
    private func swipeDelete(_ item: XCUIElement) {
        item.swipeLeft(velocity: .fast)
        let button = el("item-delete")
        if button.waitForExistence(timeout: 2) { button.tap() }
    }

    func testDontAllowInTheChat() async throws {
        try XCTSkipIf(wide)
        try await waitingThread("start: push one")
        let no = option("Don")
        see(no, 30)
        no.tap()
        see(el("question-undo"))
        see(el("question-answered"))
        try await eventually("not allowed") { try await broker.approvals().isEmpty }
        openInbox()
        see(el("inbox-clear"))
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
        see(asking(), 60)
        see(text("Which Stripe account is canonical for refunds?"))
        openInbox()
        see(el("approval-detail"))
        tab("Projects")
        openChat("Billing web")
        let eu = option("acct_9Qa")
        see(eu)
        eu.tap()
        see(el("question-undo"))
        see(el("question-answered"))
        see(text("Using"), 40)
        see(text("acct_9Qa"))
    }

    /// A question's card stands under the chat. The messages make room for it in one move, and take it back in one.
    func testTheChatMakesRoomForAQuestion() async throws {
        try XCTSkipIf(wide)
        let project = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
        try await broker.chat(project, "Check the checkout tests")
        see(said("Noted."), 60)
        gone(el("tail"), 30)
        try await Task.sleep(for: .seconds(2))
        try await glides("a question comes") { try await broker.chat(project, "which account for refunds?") }
        see(asking())
        try await glides("it is answered") { option("acct_9Qa").tap() }
        see(el("question-answered"))
    }

    private func glides(_ what: String, _ does: () async throws -> Void) async throws {
        guard let way = try await room(what, within: 60, does) else { return }
        XCTAssertGreaterThan(abs(way.to - way.from), 40, "\(what), and the messages did not move")
        XCTAssertGreaterThanOrEqual(way.places, 2, "\(what), and the messages jumped from \(way.from) to \(way.to)")
    }

    func testAThreadTagOpensTheThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: tagged fix")
        let tag = app.links.firstMatch
        see(tag, 60)
        tag.tap()
        see(el("thread-feed"))
        see(text("Okay."), 60)
    }
}

final class ThreadTests: AppCase {
    func testStepsPlanOutputAndResolve() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        openThread(el("thread-chip"))
        see(text("Patched: listen to pointerup only."), 60)
        // The three calls are one line; it opens them under itself, and a row opens in place.
        let line = all("calls-line").matching(NSPredicate(format: "label CONTAINS %@", "Ran 3 steps")).firstMatch
        see(line)
        press(line)
        see(el("calls-list"))
        let wrote = all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "pay.ts")).firstMatch
        see(wrote)
        press(wrote)
        see(el("call-page"))
        see(said("btn.addEventListener('pointerup'"))
        press(line)
        gone(el("calls-list"))
        see(text("PR #486"))

        tap("thread-capsule")
        see(el("plan-panel"))
        let last = all("plan-step").matching(NSPredicate(format: "label CONTAINS %@", "Open the PR")).firstMatch
        see(last)
        XCTAssertEqual(last.value as? String, "done")
        tap("plan-close")
        gone(el("plan-panel"))
        see(el("thread-feed"))
        tap("thread-more")
        tap("resolve")
        try await eventually("the thread can be opened again") {
            if !self.el("reopen").exists { self.tap("thread-more") }
            return self.el("reopen").waitForExistence(timeout: 2)
        }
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

    func testYourPageItsTextSizeAndYourAccounts() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await launch()
        openSettings()
        see(text("Dana"))
        let size = el("text-size")
        see(size)
        XCTAssertEqual(size.value as? String, "2 of 5")
        let row = el("go-accounts")
        let before = row.frame.height
        slide(size, from: 1, to: 4)
        XCTAssertEqual(size.value as? String, "5 of 5")
        XCTAssertGreaterThan(row.frame.height, before)
        slide(size, from: 4, to: 1)
        XCTAssertEqual(size.value as? String, "2 of 5")
        tap("go-accounts")
        see(el("settings-accounts"))
        see(el("passkeys"))
        XCTAssertTrue("\(el("passkeys").label) \(el("passkeys").value ?? "")".contains("1"), el("passkeys").label)
        leave()
        see(el("sign-out"))
        tap("page-close")
        gone(el("settings-phone"))
    }

    func testTheMachinesTabShowsMachinesAgentsAndConnections() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        see(el("machine-card"))
        see(text("linux-02"))
        tap("machines-tab-agents")
        let claude = all("agent-row").matching(NSPredicate(format: "label CONTAINS %@", "Claude Code")).firstMatch
        see(claude)
        claude.tap()
        see(el("agent-detail"))
        see(el("runs-projects"))
        leave()
        tap("open-connections")
        see(el("add-connection"))
    }
}

final class MachinesTests: AppCase {
    func testAddAMachineApproveItAndItShowsFree() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines()
        tap("add-machine")
        let command = try await pairCommand()
        try await broker.pair(command, name: "linux-03")
        see(el("approve-machine"), 90)
        tap("approve-agents")
        see(el("approve-agents-page"))
        XCTAssertTrue(el("approve-add").isHittable, "the two answers stay on the page of the agents")
        tap("sheet-back")
        try await letIn()
        see(el("pair-online"), 60)
        tap("pair-done")
        gone(el("add-machine-sheet"))
        let tile = el("machine-card")
        see(tile, 30)
        XCTAssertTrue(tile.label.hasSuffix(", Free"), tile.label)
        tile.tap()
        see(el("machine-detail"))
        machineMenu("machine-details")
        see(el("machine-system"))
    }
}

final class SchedulesTests: AppCase {
    func testANewScheduleFromTheAgenda() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await launch()
        tab("Agenda")
        tap("new-schedule-zero")
        see(el("new-schedule-sheet"))
        pick("schedule-when", "Weekdays")
        type("schedule-what", "Check the invoices of the day")
        tap("sheet-primary")
        gone(el("new-schedule-sheet"))
        see(el("agenda"))
        let row = all("agenda-row").matching(NSPredicate(format: "label CONTAINS %@", "Check the invoices")).firstMatch
        see(row)
        XCTAssertTrue(row.label.contains("Weekdays"), row.label)
    }

    func testAScriptRunNowItsLogAndPause() async throws {
        try XCTSkipIf(wide)
        let project = try await broker.project("Billing web")
        try await broker.machine("linux-02", hostScripts: true)
        try await broker.schedule(project, "Nightly backup", run: "echo backup-ok && echo 3 files")
        try await launch()
        tab("Agenda")
        tap("agenda-row")
        see(el("schedule-detail"))
        see(text("echo backup-ok"))
        tap("run-now")
        let run = all("run-row").matching(NSPredicate(format: "label ENDSWITH %@", " s")).firstMatch
        see(run, 60)
        run.tap()
        see(el("run-log"))
        XCTAssertTrue(el("run-log").label.contains("backup-ok"), el("run-log").label)
        leave()
        tap("schedule-more")
        tap("pause")
        see(el("resume"))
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
        // The chat shows the thread's row and the coordinator's note, not the thread's own words.
        see(text("start: fix the totals is done."), 90)

        tab("Search")
        let field = app.searchFields.firstMatch
        see(field)
        field.tap()
        skipKeyboardIntro()
        field.typeText("totals")
        tap("search-thread")
        see(text("Patched: listen to pointerup only."), 30)
        leave()
        tab("Search")
        let again = app.searchFields.firstMatch
        see(again)
        again.typeText("zzz")
        see(el("search-empty"))
    }

    func testSearchOpensTheChatAtTheMessage() async throws {
        try XCTSkipIf(wide)
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.silent)
        let wanted = "Fix the currency rounding first."
        try await broker.chat(p, wanted)
        for i in 1...30 { try await broker.chat(p, "Note \(i) on the release checklist.") }
        try await launch()
        openChat("Billing web")
        see(said("Note 30"))

        tab("Search")
        let field = app.searchFields.firstMatch
        see(field)
        field.tap()
        skipKeyboardIntro()
        field.typeText("currency")
        tap("search-message")
        try await stays(at: wanted, in: p)
    }
}
