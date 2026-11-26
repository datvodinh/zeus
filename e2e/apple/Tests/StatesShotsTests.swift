import XCTest

/// The screen-state boards (native-states-spec v2 §8) on iPhone: loading, empty, offline and failure, each reached
/// with the `-state` launch argument. Runs only with shots on.
final class StatesShotsTests: ShotCase {
    override func setUp() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    private func relaunch(state: String? = nil, slow: Double? = nil, keepCache: Bool = false) async throws {
        app?.terminate()
        try await launch(state: state, slow: slow, keepCache: keepCache)
    }

    /// Drags the feed down so the keyboard leaves interactively, without touching the keys.
    private func dropKeyboard() {
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.25))
        from.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.95)))
        Thread.sleep(forTimeInterval: 0.8)
    }

    /// A project with a thread waiting on an approval, as most boards need.
    private func seedWork() async throws -> String {
        try await broker.onboarded()
        let p = try await broker.project("Billing web")
        _ = try await broker.project("Docs site")
        try await broker.coordinator(Scenarios.coordinator)
        _ = try await broker.machine("linux-02", repos: ["acme/billing-web", "acme/docs"])
        try await broker.chat(p, "start: push the branch")
        try await eventually("an approval waits", 60) { try await !broker.approvals().isEmpty }
        return p
    }

    func testLoading() async throws {
        _ = try await seedWork()

        try await relaunch(state: "slow")
        print("RECORD:ProjectsLoading")
        shot("ProjectsLoading")
        see(el("project-card"), 20)
        try await Task.sleep(for: .seconds(3))

        try await relaunch(state: "cold")
        tab("Inbox")
        shot("InboxLoading")
        tab("Schedules")
        shot("SchedulesLoading")
        openMachines()
        shot("MachinesLoading")

        try await relaunch(state: "slow", slow: 6)
        openChat("Billing web")
        shot("ChatLoading")
        let chip = el("thread-chip")
        see(chip, 30)
        chip.tap()
        shot("ThreadLoading")
    }

    func testEmpty() async throws {
        try await broker.onboarded()
        try await launch()
        see(el("new-project-zero"))
        shot("ProjectsEmpty")
        tab("Inbox")
        see(el("empty"))
        shot("InboxEmpty")
        print("RECORD:InboxEmpty")
        try await Task.sleep(for: .seconds(4))
        tab("Schedules")
        see(el("new-schedule-zero"))
        shot("SchedulesEmpty")
        openMachines()
        see(el("add-machine"))
        shot("MachinesEmpty")
        tap("open-credentials")
        see(el("add-credential"))
        shot("CredentialsEmpty")

        _ = try await broker.project("Launch site")
        try await relaunch()
        openChat("Launch site")
        shot("FirstChat")
        openPanel()
        see(el("empty"))
        shot("ThreadsEmpty")
        tap("panel-files")
        see(el("scene-files"))
        shot("FilesEmpty")
        back()
        tap("panel-done")

        tab("Projects")
        tab("Projects")
        let field = app.searchFields.firstMatch
        if !field.exists { app.swipeDown() }
        see(field)
        field.tap()
        field.typeText("zebra")
        see(text("No results"))
        shot("SearchEmpty")
    }

    func testOffline() async throws {
        _ = try await seedWork()
        try await launch()
        openInbox()
        see(el("inbox-row"))
        tab("Projects")
        openChat("Billing web")
        see(el("thread-chip"), 30)
        try await Task.sleep(for: .seconds(3))

        try await relaunch(state: "offline", keepCache: true)
        openInbox()
        see(el("inbox-row"))
        see(el("offline"))
        shot("InboxOffline")
        el("inbox-row").tap()
        see(el("approval-detail"))
        see(el("offline"))
        shot("ApprovalOffline")
        dismissSheet()
        tab("Projects")
        openChat("Billing web")
        send("Ship it tonight")
        see(el("queued-message"))
        dropKeyboard()
        see(el("offline"))
        shot("ChatOffline")

        try await relaunch(state: "offline")
        shot("OfflineCold")
    }

    func testFailures() async throws {
        _ = try await seedWork()
        try await launch(state: "error")
        tab("Inbox")
        see(el("try-again"), 30)
        XCTAssertFalse(el("offline").exists, "the error scene stands in for the Reconnecting capsule")
        shot("InboxError")

        try await relaunch(state: "failing")
        openChat("Billing web")
        send("Ship it tonight")
        see(el("failed-message"), 30)
        dropKeyboard()
        shot("SendFailed")
        tab("Inbox")
        see(el("inbox-row"))
        el("inbox-row").tap()
        see(el("approval-detail"))
        tap("approve")
        see(el("action-failed"), 30)
        try await Task.sleep(for: .milliseconds(300))
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = "PApproveFailed"
        a.lifetime = .keepAlways
        add(a)
    }
}
