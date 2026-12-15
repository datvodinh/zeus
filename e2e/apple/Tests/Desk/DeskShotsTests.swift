import XCTest

/// The desk on an iPad, pictured for design review: upright with the Account sheet, then on its side with a chat
/// and a thread in the pane. Runs only with E2E_SHOTS=1 on the iPad; the pictures are `DDesk…`.
final class DeskShotsTests: ShotCase {
    // Tests run in name order, and the first one pays for the app's install and cold launch (over two minutes on a
    // hosted runner): the short test is named to run first, so the long one keeps its time for the thread.
    func testUprightAndAccount() async throws {
        try XCTSkipUnless(shots && wide)
        #if os(iOS)
            XCUIDevice.shared.orientation = .portrait
        #endif
        try await seed()
        try await launch()
        openChat("Billing web")
        shot("DeskUpright")
        tap("open-threads")
        see(el("pane"))
        shot("DeskUprightPane")
        #if os(iOS)
            tap("open-threads")
            gone(el("pane"))
            openSettings()
            see(el("settings-phone"))
            shot("DeskAccount")
        #endif
    }

    /// The thread is started through the broker, not typed: the keyboard and the wait for it cost a hosted runner
    /// more than the test's time.
    func testWorkingChatAndThreadOnItsSide() async throws {
        try XCTSkipUnless(shots && wide)
        executionTimeAllowance = 300
        landscape()
        let project = try await broker.project("Billing web")
        _ = try await broker.project("Docs site")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web", "acme/docs"])
        try await broker.chat(project, "start: push the branch")
        try await launch()
        see(el("sidebar"))
        openChat("Billing web")
        let link = threadLink()
        see(link, 90)
        shot("DeskChatWorking")
        openThread(link)
        see(el("pane"))
        shot("DeskThread")
        see(el("thread-more"))
        see(el("open-threads"))
    }
}
