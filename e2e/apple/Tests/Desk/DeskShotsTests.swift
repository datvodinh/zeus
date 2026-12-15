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

    func testWorkingChatAndThreadOnItsSide() async throws {
        try XCTSkipUnless(shots && wide)
        executionTimeAllowance = 300
        landscape()
        try await seed()
        try await launch()
        see(el("sidebar"))
        openChat("Billing web")
        shot("DeskChat")
        send("start: push the branch")
        see(needsYou(), 60)
        hideKeyboard()
        shot("DeskChatWorking")
        openThread(threadLink())
        see(el("pane"))
        shot("DeskThread")
        see(el("thread-more"))
        see(el("open-threads"))
    }
}
