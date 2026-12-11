import XCTest

/// The desk: an iPad in a regular width draws the Mac's window. The sidebar (New Project, search, Inbox, Schedules,
/// Machines, the projects as chat rows, the account), a project's chat in the main column, and the Overview, a thread
/// or a folder in the pane beside it. No project tabs.
final class DeskTests: AppCase {
    func testSidebarChatAndPane() async throws {
        try XCTSkipUnless(wide)
        turn(landscape: true)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        see(el("sidebar"))
        for id in ["new-project", "side-search", "side-inbox", "side-schedules", "side-machines", "account-menu"] {
            see(el(id))
        }
        openChat("Billing web")
        XCTAssertFalse(el("pane").exists, "the pane opens only when asked")

        tap("open-threads")
        see(el("pane"))
        see(el("overview"))
        see(el("overview-plus"))
        see(el("composer"))
        XCTAssertTrue(el("side-inbox").isHittable, "1376 wide keeps the sidebar beside the chat and the pane")

        send("start: push the branch")
        see(needsYou(), 60)
        openThread(threadLink())
        see(el("pane"))
        see(el("thread-more"))
        XCTAssertTrue(el("side-inbox").isHittable)

        tap("open-threads")
        gone(el("pane"))
        gone(el("thread-feed"))
        see(el("composer"))
    }

    func testNoProjectTabsAndThePlaces() async throws {
        try XCTSkipUnless(wide)
        turn(landscape: true)
        _ = try await broker.project("Billing web")
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        XCTAssertFalse(el("project-tabs").exists)
        XCTAssertEqual(app.segmentedControls.count, 0, "a chat has no segmented control on the desk")

        tap("side-schedules")
        see(el("all-schedules"))
        gone(el("composer"))
        tap("side-machines")
        see(el("machines-tabs"))
        see(el("machine-card"))
        tap("side-inbox")
        see(el("inbox-list"))

        tap("side-search")
        let field = el("palette-field")
        see(field)
        typeChecked(field, "Billing")
        tap("palette-project")
        gone(el("palette"))
        see(el("composer"))

        #if os(iOS)
            // The Mac's account row opens its Settings window; the iPad's opens the Account sheet.
            openSettings()
            see(el("settings-phone"))
        #endif
    }

    func testNarrowHidesTheSidebar() async throws {
        try XCTSkipUnless(wide)
        try XCTSkipIf(onMac, "the iPad upright; the Mac's window width is the pictures' to check")
        turn(landscape: false)
        _ = try await broker.project("Billing web")
        try await launch()
        openChat("Billing web")
        see(el("side-inbox"))
        XCTAssertTrue(el("side-inbox").isHittable, "the pane closed leaves the sidebar")

        tap("open-threads")
        see(el("pane"))
        hidden(el("side-inbox"))
        see(el("show-sidebar"))
        see(el("composer"))

        tap("show-sidebar")
        see(el("side-inbox"))
        tap("open-threads")
        gone(el("pane"))
        XCTAssertTrue(el("side-inbox").isHittable, "closing the pane brings the sidebar back")
    }

    private var onMac: Bool {
        #if os(macOS)
            true
        #else
            false
        #endif
    }

    /// The 13-inch iPad is 1376 wide on its side and 1032 upright, either side of the 1100 that hides the sidebar.
    private func turn(landscape: Bool) {
        #if os(iOS)
            XCUIDevice.shared.orientation = landscape ? .landscapeLeft : .portrait
        #endif
    }

    /// Waits until an element is gone or out of reach: a hidden sidebar column may stay in the tree off screen.
    private func hidden(_ e: XCUIElement, _ timeout: TimeInterval = 10, file: StaticString = #filePath, line: UInt = #line) {
        let p = NSPredicate(format: "exists == false OR hittable == false")
        let r = XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: p, object: e)], timeout: timeout)
        if r != .completed { XCTFail("still in reach: \(e)", file: file, line: line) }
    }
}
