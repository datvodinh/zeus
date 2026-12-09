import XCTest

final class AuditShotsTests: ShotCase {
    func soft(_ id: String, _ timeout: TimeInterval = 8) -> Bool {
        let e = el(id)
        guard e.waitForExistence(timeout: timeout), e.isHittable else {
            print("AUDIT-MISSING:\(id)")
            return false
        }
        e.tap()
        return true
    }

    func record(_ name: String) {
        print("RECORD:\(name)")
        Thread.sleep(forTimeInterval: 1.5)
    }

    func dim() {
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.08)).tap()
        Thread.sleep(forTimeInterval: 0.8)
    }

    func row(_ name: String) -> XCUIElement {
        all("project-row").matching(NSPredicate(format: "label CONTAINS %@", name)).firstMatch
    }

    func message(_ id: String, _ words: String) -> XCUIElement {
        all(id).containing(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
    }

    func testProjectsChatAndThread() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        let billing = try await broker.project("Billing web")
        _ = try await broker.project("Docs site")
        _ = try await broker.project("Payments")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web"])
        for i in 1...9 {
            try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
            try await Task.sleep(for: .milliseconds(400))
        }
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        see(text("On it."), 60)
        hideKeyboard()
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
        Thread.sleep(forTimeInterval: 0.6)

        app.swipeDown()
        shot("A04ProjectsPulled")
        let cancel = app.buttons["Cancel"].firstMatch
        if cancel.exists { cancel.tap() }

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
        Thread.sleep(forTimeInterval: 1.5)
        shot("A07Chat")

        for _ in 0..<4 { app.swipeDown(velocity: .fast) }
        shot("A08ChatScrolledUp")
        for _ in 0..<6 { app.swipeUp(velocity: .fast) }

        let mine = message("you-message", "start: fix")
        if mine.waitForExistence(timeout: 5) {
            record("MessageHold")
            mine.press(forDuration: 0.9)
            _ = el("hold-menu").waitForExistence(timeout: 5)
            shot("A09HoldMine")
            dim()
        }
        let theirs = message("coordinator-message", "On it")
        if theirs.waitForExistence(timeout: 5) {
            theirs.press(forDuration: 0.9)
            _ = el("hold-menu").waitForExistence(timeout: 5)
            shot("A10HoldTheirs")
            dim()
        }

        let chip = threadLink()
        if chip.waitForExistence(timeout: 10) {
            chip.press(forDuration: 1.2)
            Thread.sleep(forTimeInterval: 0.8)
            shot("A11HoldThreadLink")
            dim()
        }

        el("composer").tap()
        skipKeyboardIntro()
        el("composer").typeText("Check Firefox too")
        shot("A12ComposerTyping")
        hideKeyboard()

        if soft("composer-plus") {
            Thread.sleep(forTimeInterval: 1)
            shot("A13Attach")
            dismissSheet()
        }
        if soft("model-capsule") {
            Thread.sleep(forTimeInterval: 1)
            shot("A14Model")
            dismissSheet()
        }
        if soft("project-name-capsule") {
            shot("A15ProjectSettings")
            if !soft("settings-close", 3) { dismissSheet() }
        }

        record("OpenOverview")
        if soft("open-threads") {
            see(el("overview"))
            Thread.sleep(forTimeInterval: 1)
            shot("A16Overview")
            let files = app.segmentedControls.buttons["Files"].firstMatch
            if files.exists {
                files.tap()
                shot("A17OverviewFiles")
            }
            backFrom("Overview")
        }

        let link = threadLink()
        if link.waitForExistence(timeout: 10) {
            record("OpenThread")
            link.tap()
            see(el("thread-feed"))
            Thread.sleep(forTimeInterval: 1.5)
            shot("A18Thread")
            if soft("thread-more") {
                Thread.sleep(forTimeInterval: 0.8)
                shot("A19ThreadMore")
                dim()
            }
            if soft("thread-capsule") {
                _ = el("plan-panel").waitForExistence(timeout: 5)
                shot("A20ThreadPlan")
                if !soft("plan-close", 3) { dismissSheet() }
            }
            record("EdgeSwipeBack")
            let origin = app.coordinate(withNormalizedOffset: .zero)
            origin.withOffset(CGVector(dx: 0, dy: 400)).press(forDuration: 0.05, thenDragTo: origin.withOffset(CGVector(dx: 300, dy: 400)))
            Thread.sleep(forTimeInterval: 1.5)
            shot("A21BackFromThread")
        }
        record("BackToProjects")
        tab("Projects")
        Thread.sleep(forTimeInterval: 1.5)
        shot("A22ProjectsAgain")
    }

    func testInboxSchedulesAndMachines() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await seed()
        let p = try await broker.project("Ops")
        let pay = try await broker.project("Payments")
        try await broker.machine("build-01", hostScripts: true)
        _ = try await broker.schedule(p, "Nightly backup", run: "echo backup-ok")
        let paused = try await broker.schedule(p, "Weekly report", run: "echo report", cron: "0 9 * * 1")
        try await broker.scheduleAct(paused, "pause")
        try await broker.agent("claude-code", machines: ["linux-02"])
        try await broker.credential("STRIPE_KEY")
        try await broker.credential("DEPLOY_TOKEN", ask: true)
        try await broker.chat(pay, "start: push the branch")
        try await eventually("an approval waits", 60) { try await broker.approvals().count >= 1 }
        try await launch()

        record("OpenInbox")
        openInbox()
        Thread.sleep(forTimeInterval: 1)
        shot("B01Inbox")
        let first = el("inbox-question")
        if first.waitForExistence(timeout: 10) {
            first.swipeLeft()
            shot("B02InboxSwipe")
            first.swipeRight()
            Thread.sleep(forTimeInterval: 0.6)
            first.press(forDuration: 1.2)
            Thread.sleep(forTimeInterval: 0.8)
            shot("B03InboxHold")
            dim()
            record("OpenInboxItem")
            first.tap()
            _ = el("item-head").waitForExistence(timeout: 10)
            shot("B04InboxItem")
            back()
        }

        tab("Schedules")
        Thread.sleep(forTimeInterval: 1.5)
        shot("B05Agenda")
        if soft("all-schedules") {
            shot("B06SchedulesAll")
            let r = all("schedule-row").firstMatch
            if r.waitForExistence(timeout: 5) {
                r.press(forDuration: 1.2)
                Thread.sleep(forTimeInterval: 0.8)
                shot("B07ScheduleHold")
                dim()
                r.tap()
                _ = el("schedule-detail").waitForExistence(timeout: 5)
                shot("B08Schedule")
                back()
            }
            if soft("new-schedule") {
                Thread.sleep(forTimeInterval: 1)
                shot("B09NewSchedule")
                hideKeyboard()
                dismissSheet()
            }
        }

        openMachines()
        Thread.sleep(forTimeInterval: 1.5)
        shot("B10Machines")
        let card = el("machine-card")
        if card.waitForExistence(timeout: 10) {
            card.press(forDuration: 1.2)
            Thread.sleep(forTimeInterval: 0.8)
            shot("B11MachineHold")
            dim()
            card.tap()
            Thread.sleep(forTimeInterval: 1.5)
            shot("B12Machine")
            back()
        }
        if soft("add-machine") {
            Thread.sleep(forTimeInterval: 1)
            shot("B13AddMachine")
            dismissSheet()
        }
        if soft("open-agents") {
            Thread.sleep(forTimeInterval: 1)
            shot("B14Agents")
            back()
        }
        if soft("open-credentials") {
            Thread.sleep(forTimeInterval: 1)
            shot("B15Credentials")
            let c = el("credential-row")
            if c.waitForExistence(timeout: 5) {
                c.tap()
                Thread.sleep(forTimeInterval: 1)
                shot("B16Credential")
                back()
            }
            back()
        }
        tab("Projects")
        openSettings()
        Thread.sleep(forTimeInterval: 1)
        shot("B17Settings")
        app.swipeUp()
        shot("B18SettingsLower")
    }
}
