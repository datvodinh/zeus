import XCTest

// The scenarios and fixtures here are JSON kept on one line.
// swiftlint:disable line_length

/// The plan and thread boards: a summary, a long report shown whole, a time mark, the Threads tab with a working and a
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
        // Eleven boards and two waits on a running step: more than the four minutes a test gets by default.
        executionTimeAllowance = 300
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
        // A long post is whole: its last line is on the page and nothing folds it.
        see(app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "post again when it has gone out")).firstMatch, 30)
        XCTAssertFalse(el("post-more").exists, "a long post is still folded")
        shot("LongReport")

        let mine = app.descendants(matching: .any).matching(identifier: "you-message")
            .containing(NSPredicate(format: "label CONTAINS %@", "Keep the old export")).firstMatch
        see(mine)
        for _ in 0..<3 {
            mine.press(forDuration: 0.9)
            if el("message-reply").waitForExistence(timeout: 5) { break }
        }
        see(el("message-reply"))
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

        // The coordinator's two notes are relay lines (design system 62): folded, and one opens in place.
        // They are the thread's first rows, which the newer rows have pushed under the header and the screen
        // strip: bring the conversation down by that much first, so the touch lands on the line. A longer pull
        // would close the thread.
        see(el("relay-received"), 30)
        let origin = app.coordinate(withNormalizedOffset: .zero)
        origin.withOffset(CGVector(dx: 200, dy: 420)).press(forDuration: 0.05, thenDragTo: origin.withOffset(CGVector(dx: 200, dy: 560)))
        try await Task.sleep(for: .seconds(1))
        tap("relay-received")
        see(el("relay-body"))
        try await Task.sleep(for: .seconds(1))
        shot("ThreadRelayOpen")
        tap("relay-received")
        gone(el("relay-body"))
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

// swiftlint:enable line_length
