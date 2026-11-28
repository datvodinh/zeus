import XCTest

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
        if el("email-option").exists { shot("SignIn"); tap("email-option") }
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

/// The plan and thread boards: a summary, a long report with More, a time mark, the Threads tab with a working and a
/// done thread, a working thread with its plan capsule, steps and the plan open, and messages in a thread.
final class PlanShotsTests: ShotCase {
    static let coordinator = #"""
    {"rules":[
     {"match":["chat.message","start: plan"],"steps":[
       {"mcp":"start_thread","args":{"title":"Prepare refunds","goal":"start: refunds","needs":{"kind":"code"}}},
       {"mcp":"message_thread","args":{"thread":"{{var.thread1}}","text":"Use the EU account for these refunds."}},
       {"mcp":"message_thread","args":{"thread":"{{var.thread1}}","text":"Skip the ones already credited in October."}},
       {"mcp":"start_thread","args":{"title":"Update the docs","goal":"start: docs","needs":{"kind":"code"}}},
       {"mcp":"start_thread","args":{"title":"Check the receipts","goal":"start: receipts","needs":{"kind":"code"}}},
       {"mcp":"post_message","args":{"text":"[Prepare refunds](thread:{{var.thread1}}) is checking which customers were charged twice.\n[Update the docs](thread:{{var.thread2}}) is rewriting the refunds page."}}]},
     {"match":["chat.message","report"],"steps":[{"mcp":"post_message","args":{"text":"Here is where the refunds stand.\nThree customers were charged twice on the 14th, all through the EU account.\nTwo of them already got a credit note in October, so they are skipped.\nThe third, Northwind, is owed $2,140.18 and is ready to refund.\nThe refund export now lists the charge, the credit note and the refund on one line.\nThe docs page explains the export columns and links to the runbook.\nNothing else is waiting on you until the refund is confirmed.\nI'll post again when it has gone out."}}]},
     {"match":[""],"steps":[]}
    ]}
    """#

    static let worker = #"""
    {"rules":[
     {"match":["start: refunds"],"steps":[
       {"mcp":"post_progress","args":{"checklist":[{"text":"Find the double charges","state":"done"},{"text":"Check the credit notes","state":"now"},{"text":"Prepare refunds","state":"todo"},{"text":"Update the export","state":"todo"},{"text":"Report back","state":"todo"}]}},
       {"tool":"Bash","input":{"command":"echo 'eu: 1204 charges'","description":"Pull the EU charges"}},
       {"tool":"Bash","input":{"command":"echo 'us: 877 charges'","description":"Pull the US charges"}},
       {"tool":"Bash","input":{"command":"echo '14 credit notes'","description":"List the credit notes"}},
       {"tool":"Bash","input":{"command":"echo 'limit ok'","description":"Check the refund limits"}},
       {"text":"Found three customers charged twice on the 14th."},
       {"tool":"Bash","input":{"command":"echo '3 double charges'","description":"Query the double charges"}},
       {"tool":"Bash","input":{"command":"echo '2 credited'","description":"Match the credit notes"}},
       {"tool":"Write","input":{"file_path":"refunds.csv","content":"customer,amount\nNorthwind,2140.18\n"}},
       {"tool":"Bash","input":{"command":"sleep 300; echo done","description":"Check the October credit notes"}},
       {"text":"never"}]},
     {"match":["start: docs"],"steps":[
       {"sleep_ms":45000},
       {"mcp":"post_progress","args":{"checklist":[{"text":"Rewrite the refunds page","state":"done"},{"text":"Link the runbook","state":"done"}]}},
       {"tool":"Bash","input":{"command":"mkdir -p \"$PROJECT_FILES/docs\" && cd \"$PROJECT_FILES/docs\" && printf '# Refunds\\n' > refunds.md && printf '# Export columns\\n' > export-columns.md && printf '# Runbook links\\n' > runbook-links.md && printf 'charge,credit,refund\\n' > refunds-export.csv","description":"Write the refunds page"}},
       {"mcp":"message_coordinator","args":{"text":"The refunds page explains the export columns now."}},
       {"text":"The refunds page explains the export columns now."}]},
     {"match":["start: receipts"],"steps":[
       {"mcp":"post_progress","args":{"checklist":[{"text":"Download the receipts","state":"done"},{"text":"Match them to charges","state":"now"},{"text":"Report back","state":"todo"}]}},
       {"tool":"Bash","input":{"command":"echo '41 receipts'","description":"Download the receipts"}},
       {"fail":"The receipts export timed out"}]},
     {"match":[""],"steps":[{"text":"Okay."}]}
    ]}
    """#

    func testPlanThreadsAndMessages() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        let pid = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await broker.upload(pid, "refund-totals.png", w: 640, h: 400)
        try await broker.upload(pid, "refunds-plan.md", text: "# Refunds plan\n")
        try await launch(timeMarkSeconds: 20)
        openChat("Billing web")
        send("start: plan")
        see(text("is rewriting the refunds page"), 60)
        hideKeyboard()
        shot("Summary")

        openOverview()
        let docsRow = all("overview-working").matching(NSPredicate(format: "label CONTAINS %@", "Update the docs")).firstMatch
        see(docsRow, 20)
        docsRow.tap()
        see(el("thread-capsule"))
        see(el("open-screen"))
        _ = el("strip-doing").waitForExistence(timeout: 8)
        shot("ThreadBeforeTheScreen")
        tap("thread-back")
        backFrom("Overview")
        see(el("composer"))
        send("Keep the old export for Safari")
        hideKeyboard()
        let kept = Date()

        var docs = ""
        try await eventually("the docs thread ends its turn", 90) {
            let ts = ((try await self.broker.do(["threadList": ["project": pid]])["threads"] as? JSON)?["threads"] as? [JSON]) ?? []
            let t = ts.first { $0["title"] as? String == "Update the docs" }
            docs = t?["id"] as? String ?? ""
            return t != nil && !(t?["active"] as? Bool ?? false) && !(t?["latest"] as? String ?? "").isEmpty
        }
        openOverview()
        let finished = all("overview-done-thread").matching(NSPredicate(format: "label CONTAINS %@", "Update the docs")).firstMatch
        see(finished, 30)
        finished.tap()
        try await eventually("a finished thread says Done", 30) { self.el("thread-status").label.contains("Done") }
        XCTAssertFalse(el("thread-status").label.contains("Starting"), el("thread-status").label)
        hideKeyboard()
        shot("ThreadFinished")
        tap("thread-back")
        backFrom("Overview")
        see(el("composer"))
        _ = try await broker.do(["threadAct": ["thread": docs, "action": "resolve"]])

        let wait = 22 - Date().timeIntervalSince(kept)
        if wait > 0 { try await Task.sleep(for: .seconds(wait)) }
        try await broker.chat(pid, "report")
        see(el("post-more"), 30)
        shot("LongReport")

        let mine = app.descendants(matching: .any).matching(identifier: "you-message")
            .containing(NSPredicate(format: "label CONTAINS %@", "Keep the old export")).firstMatch
        see(mine)
        for _ in 0..<3 {
            mine.press(forDuration: 0.9)
            if el("hold-menu").waitForExistence(timeout: 5) { break }
        }
        see(el("hold-menu"))
        shot("HoldOverAFullChat")
        tap("message-forward")
        see(el("forward-sheet"))
        let target = all("forward-thread").matching(NSPredicate(format: "label CONTAINS %@", "Prepare refunds")).firstMatch
        see(target, 20)
        target.tap()
        gone(el("forward-sheet"))
        see(all("message-marks").matching(NSPredicate(format: "label CONTAINS %@", "Forwarded to")).firstMatch, 20)

        try await eventually("the docs thread is done", 60) {
            self.openOverviewIfNeeded()
            return self.el("overview-done-thread").exists && self.el("overview-working").exists
        }
        shot("OverviewThreads")
        app.swipeUp()
        try await Task.sleep(for: .seconds(1))
        shot("OverviewDone")
        panelTab("Files")
        see(el("overview-file"), 20)
        shot("OverviewFiles")
        panelTab("Schedules")
        see(el("overview-schedules"))
        try await Task.sleep(for: .seconds(1))
        shot("OverviewSchedules")
        panelTab("Threads")
        app.swipeDown()
        try await Task.sleep(for: .seconds(1))

        tap("overview-plus")
        see(el("new-thread-page"))
        try await Task.sleep(for: .seconds(1))
        shot("NewThread")
        tap("thread-back")
        see(el("overview"))

        let failed = all("overview-asking").matching(NSPredicate(format: "label CONTAINS %@", "Check the receipts")).firstMatch
        see(failed, 30)
        failed.tap()
        see(el("failure"), 30)
        try await Task.sleep(for: .seconds(1))
        shot("ThreadFailed")
        tap("thread-back")
        see(el("overview"))

        let refunds = all("overview-working").matching(NSPredicate(format: "label CONTAINS %@", "Prepare refunds")).firstMatch
        see(refunds)
        refunds.tap()
        see(el("thread-feed"), 30)
        see(el("step-row"), 60)
        try await eventually("the capsule counts the plan", 30) { self.el("thread-capsule").label.contains("2/5") }
        shot("ThreadWorking")

        tap("open-screen")
        see(el("frame-close"))
        try await Task.sleep(for: .seconds(1))
        shot("ThreadScreenOpen")
        tap("frame-close")
        gone(el("frame-close"))

        tap("thread-capsule")
        see(el("plan-panel"))
        shot("ThreadPlan")
        tap("plan-close")
        gone(el("plan-panel"))

        see(text("messages from the coordinator"), 30)
        let origin = app.coordinate(withNormalizedOffset: .zero)
        for _ in 0..<2 {
            origin.withOffset(CGVector(dx: 200, dy: 700)).press(forDuration: 0.05, thenDragTo: origin.withOffset(CGVector(dx: 200, dy: 380)))
        }
        see(el("sends-after-step"), 30)
        try await Task.sleep(for: .seconds(1))
        shot("ThreadMessages")
        origin.withOffset(CGVector(dx: 200, dy: 420)).press(forDuration: 0.05, thenDragTo: origin.withOffset(CGVector(dx: 200, dy: 560)))
        try await Task.sleep(for: .seconds(1))
        shot("ThreadBottomFade")
    }

    private func openOverviewIfNeeded() {
        if !el("overview").exists { openOverview() }
    }
}
