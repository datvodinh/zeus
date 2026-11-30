import XCTest

// The scenarios and fixtures here are JSON kept on one line.
// swiftlint:disable line_length

/// Screens captured for design review against the boards. Runs only with E2E_SHOTS=1; each picture is a
/// kept attachment named after its board (P for iPhone, D for iPad).
class ShotCase: AppCase {
    var shots: Bool { ProcessInfo.processInfo.environment["E2E_SHOTS"] == "1" }

    func shot(_ board: String) {
        Thread.sleep(forTimeInterval: 1.2)
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = (wide ? "D" : "P") + board
        a.lifetime = .keepAlways
        add(a)
    }

    func back() {
        let b = app.navigationBars.buttons.firstMatch
        if b.exists { b.tap() }
    }

    func dismissSheet() {
        #if os(iOS)
            app.swipeDown(velocity: .fast)
        #endif
        Thread.sleep(forTimeInterval: 0.8)
    }

    func hideKeyboard() {
        #if os(iOS)
            if app.keyboards.count > 0 {
                skipKeyboardIntro()
                let hide = app.keyboards.buttons["Hide keyboard"].firstMatch
                let mine = app.descendants(matching: .any).matching(identifier: "you-message").allElementsBoundByIndex
                    .last { $0.isHittable }
                if hide.exists {
                    hide.tap()
                } else if let mine {
                    mine.press(forDuration: 0.9)
                    if el("hold-menu").waitForExistence(timeout: 5) {
                        app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: 20, dy: app.frame.height * 0.3)).tap()
                        gone(el("hold-menu"))
                    }
                } else {
                    let kb = app.keyboards.firstMatch.frame
                    if kb.height > 0 {
                        let origin = app.coordinate(withNormalizedOffset: .zero)
                        let from = origin.withOffset(CGVector(dx: kb.midX, dy: max(200, kb.minY - 160)))
                        from.press(forDuration: 0.05, thenDragTo: origin.withOffset(CGVector(dx: kb.midX, dy: kb.minY + 120)))
                    }
                }
            }
        #endif
        Thread.sleep(forTimeInterval: 0.8)
    }

    func landscape() {
        #if os(iOS)
            if wide { XCUIDevice.shared.orientation = .landscapeLeft }
        #endif
    }

    func allowNotifications() {
        #if os(iOS)
            let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
            if allow.waitForExistence(timeout: 4) { allow.tap() }
        #endif
    }

    func seed() async throws {
        _ = try await broker.project("Billing web")
        _ = try await broker.project("Docs site")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web", "acme/docs"])
    }
}

/// The iPhone design-system boards (zeus/design-system/implementation-spec.md), named as on the page.
final class ShotsTests: ShotCase {
    func testProjectsChatPanelThreadAndInbox() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await seed()
        let prod = try await broker.project("Payments", env: "prod")
        try await broker.machine("prod-01", env: "prod")
        try await launch()
        openChat("Billing web")
        send("start: push the branch")
        see(needsYou(), 60)
        hideKeyboard()
        shot("ProjectChat")
        openOverview()
        shot("OverviewNeedsYou")
        panelTab("Files")
        _ = el("files-empty").waitForExistence(timeout: 10)
        shot("OverviewFilesEmpty")
        panelTab("Schedules")
        see(el("overview-schedules"))
        shot("OverviewSchedulesEmpty")
        backFrom("Overview")
        gone(el("overview"))
        openOverview("settings")
        shot("ProjectSettings")
        tap("settings-close")
        gone(el("project-settings"))
        hideKeyboard()
        let chip = threadLink()
        see(chip)
        press(chip)
        see(el("thread-feed"))
        shot("Thread")
        if !wide, el("thread-capsule").exists {
            tap("thread-capsule")
            if el("plan-panel").waitForExistence(timeout: 5) {
                shot("ThreadPlan")
                tap("plan-close")
                gone(el("plan-panel"))
            }
        }
        if !wide {
            tap("thread-back")
            gone(el("thread-capsule"))
        }

        try await broker.chat(prod, "start: push the branch")
        try await eventually("two approvals wait", 60) { try await broker.approvals().count >= 2 }
        tab("Projects")
        see(el("question-count"), 30)
        shot("Projects")
        let field = app.searchFields.firstMatch
        if !field.exists { app.swipeDown() }
        see(field)
        field.tap()
        skipKeyboardIntro()
        field.typeText("push")
        hideKeyboard()
        shot("Search")
        let cancel = app.buttons["Cancel"].firstMatch
        if cancel.exists { cancel.tap() }

        openInbox()
        see(el("inbox-question"))
        shot("Inbox")
        option("Allow").tap()
        see(el("question-undo"))
        shot("Answered")
    }

    /// The fourth Text size step (`.xxxLarge`): taller project rows and question panels.
    func testLargeText() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await seed()
        let prod = try await broker.project("Payments", env: "prod")
        try await broker.machine("prod-01", env: "prod")
        try await launch(textSize: 3)
        try await broker.chat(prod, "start: push the branch")
        try await eventually("an approval waits", 60) { try await broker.approvals().count >= 1 }
        see(el("question-count"), 30)
        shot("ProjectsLargeText")
        openInbox()
        see(el("inbox-question"))
        shot("InboxLargeText")
        openSettings()
        see(el("text-size"))
        XCTAssertEqual(el("text-size").value as? String, "4 of 5")
        shot("AccountLargeText")
    }

    func testSchedulesMachinesAndAccount() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await seed()
        let p = try await broker.project("Ops")
        try await broker.machine("build-01", hostScripts: true)
        let ok = try await broker.schedule(p, "Nightly backup", run: "echo backup-ok")
        let bad = try await broker.schedule(p, "Refresh the cache", run: "echo warming && exit 3", cron: "0 * * * *")
        let paused = try await broker.schedule(p, "Weekly report", run: "echo report", cron: "0 9 * * 1")
        try await broker.scheduleAct(paused, "pause")
        try await broker.scheduleAct(ok, "run_now")
        try await broker.scheduleAct(bad, "run_now")
        try await broker.agent("claude-code", machines: ["linux-02"])
        try await broker.agent("codex", machines: ["build-01"])
        try await broker.credential("STRIPE_KEY")
        try await broker.credential("DEPLOY_TOKEN", env: "staging", ask: true)
        try await broker.credential("PROD_DB_URL", env: "prod")
        try await launch()
        tab("Schedules")
        see(el("agenda-failed"), 90)
        shot("Agenda")
        tap("all-schedules")
        see(el("schedule-row"))
        shot("SchedulesAll")
        all("schedule-row").matching(NSPredicate(format: "label CONTAINS %@", "Nightly backup")).firstMatch.tap()
        see(el("schedule-detail"))
        shot("Schedule")
        back()
        all("schedule-row").matching(NSPredicate(format: "label CONTAINS %@", "Weekly report")).firstMatch.tap()
        see(el("schedule-detail"))
        shot("SchedulePaused")
        back()
        tap("new-schedule")
        see(el("new-schedule-sheet"))
        type("schedule-what", "Check the deploy and tell me what changed")
        shot("NewSchedule")
        tap("repeat-weekdays")
        hideKeyboard()
        dismissSheet()

        openMachines()
        see(el("machine-card"))
        shot("Machines")
        tap("open-agents")
        _ = el("agent-list").waitForExistence(timeout: 10)
        shot("Agents")
        back()
        tap("open-credentials")
        shot("Credentials")
        tab("Projects")
        openSettings()
        shot("Account")
    }
}

final class OnboardingShotsTests: ShotCase {
    override var claims: Bool { true }

    func testOnboarding() async throws {
        try XCTSkipUnless(shots)
        landscape()
        try await launch(signedIn: false, setup: true)
        see(el("welcome-continue"))
        print("RECORD:Welcome")
        try await Task.sleep(for: .seconds(4))
        shot("Welcome")
        tap("welcome-continue")
        if el("email-option").exists {
            shot("SignIn")
            tap("email-option")
        }
        type("email", "dana@example.com")
        shot(el("email-option").exists ? "SignInEmail" : "SignIn")
        tap("email-start")
        let code = try await broker.mailCode("dana@example.com")
        type("code", code)
        shot("SignInCode")
        tap("email-finish")
        if !el("connect").waitForExistence(timeout: 5), el("email-finish").exists { el("email-finish").tap() }
        see(el("connect"))
        allowNotifications()
        shot("ConnectAI")
        tap("connect-claude-code")
        let paste = app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'sign-in-method' AND label CONTAINS 'Paste a token'")).firstMatch
        see(paste)
        paste.tap()
        type("key-input", "sk-ant-oat01-test-token-0000")
        tap("sign-in-save")
        see(el("signed-in-title"), 30)
        tap("sign-in-done")
        see(el("connected"))
        tap("connect-github")
        type("github-token", "ghp_test0000000000000000000000000000")
        all("sheet-primary").allElementsBoundByIndex.last { $0.isHittable }?.tap()
        try await eventually("GitHub is connected") { self.all("connected").count >= 2 }
        gone(text("GitHub connected"), 10)
        shot("Connect")
        tap("continue")
        see(el("command"))
        XCTAssertTrue(el("pair-waiting").label.contains("Waiting for your computer"), el("pair-waiting").label)
        shot("Pair")
        try await broker.pair(el("command").label, name: "linux-02")
        see(el("approve-machine"), 90)
        shot("PairApprove")
        tap("approve-agents")
        see(el("approve-agents-page"))
        shot("PairAgents")
        tap("back")
        see(el("approve-machine"))
        tap("approve-add")
        see(el("continue"))
        shot("PairDone")
    }
}

/// The agent activity boards: thinking, a live turn, waiting on you, failed and done, from one project.
final class ActivityShotsTests: ShotCase {
    static let coordinator = #"""
        {"rules":[
         {"match":["chat.message","start: done"],"steps":[{"mcp":"start_thread","args":{"title":"Fix Safari checkout","goal":"start: done","needs":{"kind":"code"}}}]},
         {"match":["chat.message","start: crash"],"steps":[{"mcp":"start_thread","args":{"title":"Check Edge and Firefox","goal":"start: crash","needs":{"kind":"code"}}}]},
         {"match":["chat.message","start: think"],"steps":[{"mcp":"start_thread","args":{"title":"Reconcile invoices","goal":"start: think","needs":{"kind":"code"}}}]},
         {"match":["chat.message","start: live"],"steps":[{"mcp":"start_thread","args":{"title":"Patch pay.ts","goal":"start: live","needs":{"kind":"code"}}}]},
         {"match":["chat.message","start: wait"],"steps":[{"mcp":"start_thread","args":{"title":"Merge the fix","goal":"start: wait","needs":{"kind":"code"}}}]},
         {"match":[""],"steps":[{"text":"noted"}]}
        ]}
        """#

    static let worker = #"""
        {"rules":[
         {"match":["start: done"],"steps":[
           {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"now"},{"text":"Open the PR","state":"todo"}]}},
           {"think":"Safari fires touchend then click. The touchend handler disables the button, so click never submits."},
           {"text":"Reproduced. WebKit fires `touchend` and `click`. The first disables the button, so the second, which submits, is dropped."},
           {"tool":"Bash","input":{"command":"echo '40 passed'","description":"Run the checkout tests"}},
           {"tool":"Write","input":{"file_path":"pay.ts","content":"btn.addEventListener('pointerup', submit, { once: true })\n"}},
           {"text":"Both tests pass now. The handler listens to `pointerup` once, so the ghost click never reaches `submit`."},
           {"mcp":"report_output","args":{"kind":"pr","name":"PR #486","url":"https://example.com/pr/486"}},
           {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"done"},{"text":"Open the PR","state":"done"}]}},
           {"text":"Fixed. Pay now submits once in Safari, Edge and Firefox."}]},
         {"match":["start: crash"],"steps":[
           {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Check Edge and Firefox","state":"now"},{"text":"Open the PR","state":"todo"}]}},
           {"text":"Checkout loads in Edge 131. Trying Pay now with the test card."},
           {"tool":"Bash","input":{"command":"echo 'edge ok'","description":"Open Edge"}},
           {"fail":"linux-02 went offline"}]},
         {"match":["start: think"],"steps":[
           {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"now"},{"text":"Fix the handler","state":"todo"},{"text":"Check Edge and Firefox","state":"todo"},{"text":"Open the PR","state":"todo"}]}},
           {"think":"Looking at the refund export."},{"sleep_ms":200000}]},
         {"match":["start: live"],"steps":[
           {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"done"},{"text":"Check Edge and Firefox","state":"now"},{"text":"Open the PR","state":"todo"}]}},
           {"think":"Safari fires touchend then click."},
           {"text":"Reproduced. WebKit fires `touchend` and `click`. The first disables the button, so the second, which submits, is dropped."},
           {"tool":"Bash","input":{"command":"echo 'pnpm test checkout: 40 passed'","description":"Run the checkout tests"}},
           {"tool":"Write","input":{"file_path":"pay.ts","content":"btn.addEventListener('pointerup', submit, { once: true })\n"}},
           {"text":"Patched the handler to listen to `pointerup` once. Running the checkout tests, then Safari end to end."},
           {"tool":"Bash","input":{"command":"sleep 200; echo done","description":"Safari end to end"}},
           {"text":"never"}]},
         {"match":["start: wait"],"steps":[
           {"text":"Both tests pass now. The PR is ready. Merging needs your approval."},
           {"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Merge PR #486"}},
           {"text":"Merged."}]},
         {"match":[""],"steps":[{"text":"Okay."}]}
        ]}
        """#

    func openThread(_ title: String) {
        let chip = app.buttons.matching(NSPredicate(format: "(identifier == 'thread-chip' OR identifier == 'connector') AND label CONTAINS %@", title)).firstMatch
        see(chip, 60)
        chip.tap()
        see(el("thread-feed"))
    }

    func testActivity() async throws {
        try XCTSkipUnless(shots)
        let pid = try await broker.project("Billing web")
        landscape()
        try await launch()
        openChat("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        for t in ["start: done", "start: crash", "start: think", "start: live", "start: wait"] {
            try await broker.chat(pid, t)
            try await Task.sleep(for: .seconds(2))
        }

        openThread("Reconcile invoices")
        see(el(wide ? "activity-line" : "open-screen"), 30)
        shot("ThreadThinking")
        if !wide {
            print("RECORD:ThreadThinking")
            try await Task.sleep(for: .seconds(6))
        }
        backToChat()

        openThread("Patch pay.ts")
        see(el(wide ? "output-peek" : "step-row"), 60)
        shot("ThreadLive")
        if !wide {
            print("RECORD:ThreadLive")
            try await Task.sleep(for: .seconds(6))
        }
        backToChat()

        openThread("Merge the fix")
        see(el("question"), 60)
        send("Also check Firefox on Windows.")
        hideKeyboard()
        shot("ThreadWaiting")
        backToChat()

        openThread("Check Edge and Firefox")
        see(el("failure"), 60)
        shot("ThreadFailed")
        backToChat()

        openThread("Fix Safari checkout")
        if wide {
            see(el("done-line"), 60)
        } else {
            try await eventually("the thread says Done", 60) { self.el("thread-status").label.contains("Done") }
        }
        shot("ThreadDone")
    }

    func backToChat() {
        if wide {
            openChat("Billing web")
        } else {
            tap("thread-back")
            gone(el("thread-capsule"))
            see(el("composer"))
        }
    }
}

// swiftlint:enable line_length
