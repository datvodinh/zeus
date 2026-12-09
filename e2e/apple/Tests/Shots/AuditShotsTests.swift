import XCTest

final class AuditShotsTests: ShotCase {
    override var executionTimeAllowance: TimeInterval {
        get { 300 }
        set { _ = newValue }
    }

    func soft(_ id: String, _ timeout: TimeInterval = 8) -> Bool {
        let e = el(id)
        guard e.waitForExistence(timeout: timeout), e.isHittable else {
            print("AUDIT-MISSING:\(id)")
            return false
        }
        e.tap()
        return true
    }

    func pause(_ s: TimeInterval) {
        Thread.sleep(forTimeInterval: s)
    }

    func record(_ name: String) {
        print("RECORD:\(name)")
        Thread.sleep(forTimeInterval: 1.5)
    }

    func dim() {
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.06)).tap()
        Thread.sleep(forTimeInterval: 0.8)
    }

    func row(_ name: String) -> XCUIElement {
        all("project-row").matching(NSPredicate(format: "label CONTAINS %@", name)).firstMatch
    }

    func message(_ id: String, _ words: String) -> XCUIElement {
        all(id).containing(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
    }

    func drag(_ from: CGFloat, _ to: CGFloat) {
        let o = app.coordinate(withNormalizedOffset: .zero)
        let h = app.frame.height
        o.withOffset(CGVector(dx: 200, dy: h * from)).press(forDuration: 0.05, thenDragTo: o.withOffset(CGVector(dx: 200, dy: h * to)))
        Thread.sleep(forTimeInterval: 1)
    }

    func chat() async throws -> String {
        let billing = try await broker.project("Billing web")
        _ = try await broker.project("Docs site")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web"])
        for i in 1...9 {
            try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
            try await Task.sleep(for: .milliseconds(300))
        }
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        see(text("On it."), 60)
        hideKeyboard()
        pause(2)
        return billing
    }

    func testA1ProjectsList() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        _ = try await chat()
        tab("Projects")
        see(row("Billing web"))
        shot("A01Projects")
        record("ProjectHold")
        row("Billing web").press(forDuration: 1.2)
        _ = el("hold-pin-project").waitForExistence(timeout: 5)
        shot("A02ProjectHold")
        dim()
        row("Docs site").swipeLeft()
        shot("A03ProjectSwipe")
        row("Docs site").swipeRight()
        pause(0.6)
        if soft("open-account") {
            shot("A05Account")
            if !soft("account-done", 3) { dismissSheet() }
        }
        if soft("new-project-phone") {
            shot("A06NewProject")
            if !soft("new-project-close", 3) { dismissSheet() }
        }
        record("OpenChat")
        row("Billing web").tap()
        see(el("composer"))
        pause(2)
        record("ChatPullDown")
        drag(0.3, 0.85)
        drag(0.3, 0.85)
        pause(1.5)
        shot("A07AfterPullDown")
    }

    func testA2ChatHold() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        _ = try await chat()
        shot("A08Chat")
        drag(0.35, 0.7)
        shot("A09ChatScrolledUp")
        drag(0.7, 0.2)
        drag(0.7, 0.2)
        let mine = message("you-message", "start: fix")
        if mine.waitForExistence(timeout: 5) {
            record("MessageHold")
            mine.press(forDuration: 0.9)
            pause(1)
            shot("A10HoldMine")
            dim()
        }
        let theirs = message("coordinator-message", "On it")
        if theirs.waitForExistence(timeout: 5) {
            theirs.press(forDuration: 0.9)
            pause(1)
            shot("A11HoldTheirs")
            dim()
        }
        let again = message("you-message", "start: fix")
        if again.waitForExistence(timeout: 5) {
            let from = again.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.5))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 140, dy: 0)))
            pause(1)
            shot("A13SwipeReply")
            hideKeyboard()
        }
        let chip = threadLink()
        if chip.waitForExistence(timeout: 10) {
            chip.press(forDuration: 1.2)
            pause(1)
            shot("A12HoldThreadLink")
            if el("thread-feed").exists { tap("thread-back") } else { dim() }
        }
    }

    func testA3ComposerAndSheets() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        _ = try await chat()
        el("composer").tap()
        skipKeyboardIntro()
        el("composer").typeText("Check Firefox too")
        pause(0.8)
        shot("A13ComposerTyping")
        hideKeyboard()
        if soft("composer-plus") {
            pause(1.2)
            shot("A14Attach")
            dismissSheet()
        }
        if soft("model-capsule") {
            pause(1.2)
            shot("A15Model")
            dismissSheet()
        }
        if soft("project-name-capsule") {
            pause(1)
            shot("A16ProjectSettings")
            if !soft("settings-close", 3) { dismissSheet() }
        }
    }

    func testA4OverviewAndThread() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        _ = try await chat()
        record("OpenOverview")
        if soft("open-threads") {
            see(el("overview"))
            pause(1)
            shot("A17Overview")
            let files = app.segmentedControls.buttons["Files"].firstMatch
            if files.exists {
                files.tap()
                pause(1)
                shot("A18OverviewFiles")
            }
            backFrom("Overview")
        }
        let link = threadLink()
        if link.waitForExistence(timeout: 10) {
            record("OpenThread")
            link.tap()
            see(el("thread-feed"))
            pause(1.5)
            shot("A19Thread")
            if soft("thread-more") {
                pause(1)
                shot("A20ThreadMore")
                dim()
            }
            if soft("thread-capsule") {
                pause(1.2)
                shot("A21ThreadPlan")
                if !soft("plan-close", 3) { dismissSheet() }
            }
        }
    }

    func testB1Inbox() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        let pay = try await broker.project("Payments")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await broker.chat(pay, "start: push the branch")
        try await broker.chat(pay, "which account for refunds?")
        try await eventually("an approval waits", 60) { try await broker.approvals().count >= 1 }
        try await launch()
        record("OpenInbox")
        openInbox()
        pause(1.5)
        shot("B01Inbox")
        let first = all("inbox-row").firstMatch
        if first.waitForExistence(timeout: 10) {
            first.swipeLeft()
            shot("B02InboxSwipe")
            first.swipeRight()
            pause(0.8)
            first.press(forDuration: 1.2)
            pause(1)
            shot("B03InboxHold")
            if el("item-head").exists { back() } else { dim() }
            pause(1)
            record("OpenInboxItem")
            all("inbox-row").firstMatch.tap()
            pause(1.5)
            shot("B04InboxItem")
            back()
        }
        let q = el("inbox-question")
        if q.waitForExistence(timeout: 10) {
            q.tap()
            pause(1.5)
            shot("B05InboxQuestion")
            back()
        }
    }

    func testB2Schedules() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await seed()
        let p = try await broker.project("Ops")
        try await broker.machine("build-01", hostScripts: true)
        let ok = try await broker.schedule(p, "Nightly backup", run: "echo backup-ok")
        let paused = try await broker.schedule(p, "Weekly report", run: "echo report", cron: "0 9 * * 1")
        try await broker.scheduleAct(paused, "pause")
        try await broker.scheduleAct(ok, "run_now")
        try await launch()
        tab("Schedules")
        pause(2)
        shot("B06Agenda")
        if soft("all-schedules") {
            pause(1)
            shot("B07SchedulesAll")
            let r = all("schedule-row").firstMatch
            if r.waitForExistence(timeout: 5) {
                r.press(forDuration: 1.2)
                pause(1)
                shot("B08ScheduleHold")
                if el("schedule-detail").exists { back() } else { dim() }
                pause(1)
                all("schedule-row").firstMatch.tap()
                pause(1.5)
                shot("B09Schedule")
                back()
            }
            if soft("new-schedule") {
                pause(1.2)
                shot("B10NewSchedule")
                hideKeyboard()
                dismissSheet()
            }
        }
    }

    func testB3MachinesAndSettings() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await seed()
        try await broker.agent("claude-code", machines: ["linux-02"])
        try await broker.credential("STRIPE_KEY")
        try await broker.credential("DEPLOY_TOKEN", ask: true)
        try await launch()
        openMachines()
        pause(2)
        shot("B11Machines")
        let card = el("machine-card")
        if card.waitForExistence(timeout: 10) {
            card.press(forDuration: 1.2)
            pause(1)
            shot("B12MachineHold")
            if el("machine-detail").exists || app.navigationBars.buttons.count > 0, !el("machine-card").isHittable { back() } else { dim() }
            pause(1)
            el("machine-card").tap()
            pause(1.5)
            shot("B13Machine")
            back()
        }
        if soft("add-machine") {
            pause(1.2)
            shot("B14AddMachine")
            dismissSheet()
        }
        if soft("open-agents") {
            pause(1.2)
            shot("B15Agents")
            back()
        }
        if soft("open-credentials") {
            pause(1.2)
            shot("B16Credentials")
            back()
        }
        tab("Projects")
        openSettings()
        pause(1)
        drag(0.8, 0.3)
        shot("B17SettingsLower")
    }
}
