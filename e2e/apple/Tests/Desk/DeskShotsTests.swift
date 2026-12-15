import XCTest

/// The desk on an iPad, pictured for design review: a chat beside the sidebar and a thread in the pane on its side,
/// then upright and the Account sheet. Runs only with E2E_SHOTS=1 on the iPad; the pictures are `DDesk…`.
final class DeskShotsTests: ShotCase {
    func testChatAndThreadOnItsSide() async throws {
        try XCTSkipUnless(shots && wide)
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
        see(el("thread-more"))
        shot("DeskThread")
    }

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
}
