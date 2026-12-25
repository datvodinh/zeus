import XCTest

/// The desk: an iPad in a regular width draws the Mac's window. The sidebar, a project's chat in the main column, and
/// its threads, a thread or a file in the pane beside it. Search opens a message at the message, and Escape closes the
/// palette, then the pane.
final class DeskTests: AppCase {
    private func start() async throws {
        try XCTSkipUnless(wide)
        landscape()
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
    }

    func testSidebarChatAndPane() async throws {
        try await start()
        see(el("sidebar"))
        for id in ["hide-sidebar", "side-search", "side-inbox", "side-schedules", "side-machines", "new-project", "side-account"] { see(el(id)) }
        openChat("Billing web")
        XCTAssertFalse(el("pane").exists, "the pane opens only when asked")

        tap("open-threads")
        see(el("pane"))
        see(el("overview"))
        see(el("new-thread"))
        see(el("composer"))
        XCTAssertTrue(el("side-inbox").isHittable, "on its side an iPad keeps the sidebar beside the chat and the pane")
        XCTAssertLessThan(el("project-name-capsule").frame.maxX, el("overview-threads").frame.minX, "the chat's bar and the pane's stand apart")
        XCTAssertGreaterThan(el("new-thread").frame.minX, el("composer").frame.maxX, "the pane's buttons stand over the pane")

        send("start: push the branch")
        see(asking(), 60)
        openThread(threadLink())
        see(el("thread-more"))
        try await eventually("the thread's title says how it is") { (self.el("thread-capsule").value as? String)?.contains("Needs you") == true }
        see(el("composer"))
        XCTAssertTrue(el("side-inbox").isHittable)
        tap("pane-back")
        see(el("overview"))
        tap("new-thread")
        see(el("new-thread-page"))
        tap("pane-back")
        see(el("new-thread"))

        tap("open-threads")
        gone(el("pane"))
        see(asking())
        tap("hide-sidebar")
        see(el("show-sidebar"))
        XCTAssertEqual(el("show-sidebar").value as? String, "1 waiting", "the Inbox's count stays with the button")
        tap("show-sidebar")
        see(el("side-inbox"))
    }

    func testThePlacesAndThePalette() async throws {
        try await start()
        openChat("Billing web")
        tap("side-schedules")
        see(el("new-schedule-zero"))
        gone(el("composer"))
        tap("new-schedule-zero")
        let words = el("schedule-what")
        see(words)
        try await eventually("a sheet that opens with the keyboard shows what it holds over its buttons") {
            words.isHittable && words.frame.maxY < self.el("sheet-primary").frame.minY
        }
        tap("sheet-close")
        gone(el("new-schedule-sheet"))
        tap("side-machines")
        see(el("machine-card"))
        tap("side-inbox")
        see(el("inbox-clear"))

        tap("side-search")
        let field = el("palette-field")
        see(field)
        typeChecked(field, "Bi")
        let top = field.frame.minY
        typeChecked(field, "lling")
        XCTAssertEqual(field.frame.minY, top, accuracy: 1, "the search card moved while you typed")
        tap("palette-project")
        gone(el("palette"))
        see(el("composer"))
    }

    #if os(iOS)
        /// The 11-inch iPad is 1210 wide on its side and 834 upright, either side of the 1100 that hides the sidebar.
        func testNarrowHidesTheSidebar() async throws {
            try await start()
            XCUIDevice.shared.orientation = .portrait
            openChat("Billing web")
            see(el("side-inbox"))
            XCTAssertTrue(el("side-inbox").isHittable, "the pane closed leaves the sidebar")

            tap("open-threads")
            see(el("pane"))
            hidden(el("side-inbox"))
            see(el("composer"))

            tap("show-sidebar")
            see(el("side-inbox"))
            app.coordinate(withNormalizedOffset: CGVector(dx: 0.6, dy: 0.5)).tap()
            hidden(el("side-inbox"))
            see(el("pane"))

            tap("open-threads")
            gone(el("pane"))
            see(el("side-inbox"))
            XCTAssertTrue(el("side-inbox").isHittable, "closing the pane brings the sidebar back")
        }

        func testALongChatNeverJumpsOnTheWayUp() async throws {
            try XCTSkipUnless(wide)
            executionTimeAllowance = 300
            landscape()
            let billing = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
            try await uneven(billing, "Billing web")
            try await launch()
            openChat("Billing web")
            see(said("Billing web, note 24."))
            try await climbs(billing, "Billing web")
        }

        /// Waits until an element is gone or out of reach: a hidden sidebar column may stay in the tree off screen.
        private func hidden(_ e: XCUIElement, _ timeout: TimeInterval = 10, file: StaticString = #filePath, line: UInt = #line) {
            let p = NSPredicate(format: "exists == false OR hittable == false")
            let r = XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: p, object: e)], timeout: timeout)
            if r != .completed { XCTFail("still in reach: \(e)", file: file, line: line) }
        }
    #endif

    func testSearchOpensTheMessage() async throws {
        try XCTSkipUnless(wide)
        landscape()
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        let wanted = "Fix the currency rounding first."
        try await broker.chat(p, wanted)
        for i in 1...24 { try await broker.chat(p, "Note \(i) on the release checklist.") }
        try await launch()
        openChat("Billing web")
        see(said("Noted."))
        XCTAssertFalse(said(wanted).exists && said(wanted).isHittable, "the chat opens at its end")

        tap("side-search")
        let field = el("palette-field")
        see(field)
        typeChecked(field, "currency")
        tap("palette-message")
        gone(el("palette"))
        see(el("composer"))
        let shown = XCTNSPredicateExpectation(predicate: NSPredicate(format: "exists == true AND hittable == true"), object: said(wanted))
        XCTAssertEqual(XCTWaiter.wait(for: [shown], timeout: 10), .completed, "the chat scrolls to the found message")
        see(el("scroll-to-bottom"))
    }

    func testAnotherLongChatOpensAtItsEnd() async throws {
        try XCTSkipUnless(wide)
        landscape()
        let names = ["Billing web", "Docs site"]
        for name in names {
            let p = try await broker.project(name)
            try await broker.coordinator(Scenarios.coordinator)
            try await uneven(p, name, 20)
        }
        try await launch()
        for turn in 1...6 {
            let name = names[turn % 2]
            openChat(name)
            let last = said("\(name), note 20.")
            see(last)
            let shown = XCTNSPredicateExpectation(predicate: NSPredicate(format: "hittable == true"), object: last)
            XCTAssertEqual(XCTWaiter.wait(for: [shown], timeout: 5), .completed, "turn \(turn): \(name) opened away from its end")
            XCTAssertFalse(el("scroll-to-bottom").exists, "turn \(turn): the arrow is up over \(name) at its end")
        }
    }

    #if os(macOS)
        func testEscapeClosesThePaletteThenThePane() async throws {
            try await start()
            openChat("Billing web")
            escape()
            see(el("composer"))
            XCTAssertTrue(el("side-inbox").isHittable, "with nothing open Escape does nothing")

            tap("open-threads")
            see(el("pane"))
            tap("side-search")
            see(el("palette-field"))
            escape()
            gone(el("palette"))
            see(el("pane"))
            escape()
            gone(el("pane"))
            see(el("composer"))
        }

        private func escape() { app.typeKey(XCUIKeyboardKey.escape.rawValue, modifierFlags: []) }
    #endif
}
