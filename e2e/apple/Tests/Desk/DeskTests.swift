import XCTest

/// The desk: an iPad in a regular width has the Mac's columns. The icons at the edge, the projects, a chat in the main
/// column, and its threads, a thread or a file in the pane beside it. Search opens a message at the message, and Escape
/// closes the palette, then the pane.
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
        for id in ["hide-sidebar", "side-chats", "side-inbox", "side-schedules", "side-machines", "side-agents", "side-keys", "side-account"] {
            see(el(id))
        }
        see(el("new-project"))
        openChat("Billing web")
        XCTAssertFalse(el("pane").exists, "the pane opens only when asked")

        tap("open-threads")
        see(el("pane"))
        see(el("overview"))
        see(el("new-thread"))
        see(el("composer"))
        XCTAssertTrue(projectRow("Billing web").isHittable, "on its side an iPad keeps the projects beside the chat and the pane")
        XCTAssertLessThan(el("project-name-capsule").frame.maxX, el("overview-threads").frame.minX, "the chat's bar and the pane's stand apart")
        XCTAssertGreaterThan(el("new-thread").frame.minX, el("composer").frame.maxX, "the pane's buttons stand over the pane")

        send("start: push the branch")
        see(asking(), 60)
        openThread(threadLink())
        see(el("thread-more"))
        try await eventually("the thread's title says how it is") { (self.el("thread-capsule").value as? String)?.contains("Needs you") == true }
        see(el("composer"))
        XCTAssertTrue(projectRow("Billing web").isHittable)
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
        // XCTest also finds what is hidden, but not the rows of a list that is away.
        gone(projectRow("Billing web"))
        XCTAssertEqual(el("side-inbox").value as? String, "1 waiting", "the icons stay, and the Inbox with its count")
        tap("side-inbox")
        see(el("approval-detail"))
        see(el("inbox-row"))
        gone(projectRow("Billing web"))
        XCTAssertFalse(el("show-sidebar").exists || el("hide-sidebar").exists, "the Inbox's list is not yours to hide")
        tap("side-chats")
        see(el("chat-feed"))
        // The question still stands in the place of the message box.
        tap("question-fold")
        see(el("composer"))
        tap("show-sidebar")
        see(projectRow("Billing web"))
    }

    /// All buttons at the top are as large and as far from each other, on one line with the project's name, which stands
    /// over the middle of its chat. What the coordinator shows there is as wide as the message box, and what a thread says
    /// begins in the pane.
    func testTheBarsStandOnOneLine() async throws {
        try await start()
        openChat("Billing web")
        tap("open-threads")
        see(el("new-thread"))
        let (side, new, plus, pane) = (el("hide-sidebar").frame, el("new-project").frame, el("new-thread").frame, el("open-threads").frame)
        for (name, button) in [("sidebar", side), ("new project", new), ("plus", plus), ("pane", pane)] {
            XCTAssertEqual(button.width, 44, accuracy: 0.6, name)
            XCTAssertEqual(button.height, 44, accuracy: 0.6, name)
        }
        for id in ["side-chats", "side-title", "new-project", "project-name-capsule", "overview-threads", "new-thread", "open-threads"] {
            XCTAssertEqual(el(id).frame.midY, side.midY, accuracy: 0.6, id)
        }
        XCTAssertEqual(side.minX - new.maxX, 8, accuracy: 0.6, "the button that hides the projects stands beside their plus")
        XCTAssertEqual(pane.minX - plus.maxX, 8, accuracy: 0.6)
        XCTAssertEqual(app.windows.firstMatch.frame.maxX - pane.maxX, 16, accuracy: 0.6, "the last button is 16 from the edge")
        let chat = (side.maxX + 16, el("pane").frame.minX)
        XCTAssertEqual(el("project-name-capsule").frame.midX, (chat.0 + chat.1) / 2, accuracy: 0.6, "the middle of the chat")

        send("start: fix Safari checkout")
        see(threadLink(), 60)
        openThread(threadLink())
        let end = all("tail").matching(NSPredicate(format: "label == 'Ready for review'")).firstMatch
        see(end, 60)
        XCTAssertGreaterThanOrEqual(end.frame.minX, el("pane").frame.minX, "the thread begins to the left of its pane")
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
        gone(projectRow("Billing web"))
        tap("side-agents")
        see(el("agent-list"))
        see(el("agent-detail"))
        tap("side-keys")
        see(el("empty-add-connection"))
        tap("side-inbox")
        see(el("inbox-clear"))

        app.typeKey("k", modifierFlags: .command)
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
        /// The 11-inch iPad is 1210 wide on its side and 834 upright, either side of the 1100 that hides the projects.
        func testNarrowHidesTheSidebar() async throws {
            try await start()
            XCUIDevice.shared.orientation = .portrait
            openChat("Billing web")
            XCTAssertTrue(projectRow("Billing web").isHittable, "the pane closed leaves the projects")

            tap("open-threads")
            see(el("pane"))
            hidden(projectRow("Billing web"))
            XCTAssertTrue(el("side-inbox").isHittable, "the icons stay")
            see(el("composer"))

            tap("show-sidebar")
            see(projectRow("Billing web"))
            app.coordinate(withNormalizedOffset: CGVector(dx: 0.6, dy: 0.5)).tap()
            hidden(projectRow("Billing web"))
            see(el("pane"))

            tap("open-threads")
            gone(el("pane"))
            see(projectRow("Billing web"))
            XCTAssertTrue(projectRow("Billing web").isHittable, "closing the pane brings the projects back")
        }

        /// The columns follow a finger on their edge. The next start opens the project you were in, though it is not the first
        /// of the list, with the columns as wide as you left them.
        func testTheWindowComesBackAsYouLeftIt() async throws {
            try XCTSkipUnless(wide)
            landscape()
            let names = ["Billing web", "Docs site"]
            for name in names {
                _ = try await broker.project(name)
                try await broker.coordinator(Scenarios.silent)
            }
            try await launch()
            for name in names { see(projectRow(name)) }
            let lower = names.max { projectRow($0).frame.minY < projectRow($1).frame.minY } ?? ""
            openChat(lower)
            tap("open-threads")
            see(el("pane"))
            let first = edges

            // The chat between them keeps 400 points, so both can go this far and not much further.
            let way: CGFloat = 30
            drag(edge: first.side, by: way)
            try await eventually("the list's edge goes from \(first.side) to \(way) further") { abs(self.edges.side - first.side - way) < 8 }
            drag(edge: first.pane, by: -way)
            try await eventually("the pane's edge goes from \(first.pane) to \(way) before it") { abs(first.pane - self.edges.pane - way) < 8 }
            let left = edges

            app.terminate()
            try await launch(keepCache: true)
            try await eventually("the app opens \(lower)", 20) { self.el("project-name-capsule").label.hasPrefix(lower) }
            if !el("pane").waitForExistence(timeout: 2) { tap("open-threads") }
            see(el("pane"))
            XCTAssertEqual(edges.side, left.side, accuracy: 1, "the list did not keep its width")
            XCTAssertEqual(edges.pane, left.pane, accuracy: 1, "the pane did not keep its width")

            at(edge: left.pane).doubleTap()
            try await eventually("two taps give the pane its own width") { abs(self.edges.pane - first.pane) < 1 }
        }

        /// Where the list ends and the pane begins. A region is a mark at its top left and has no width of its own, so the
        /// list's last button tells its edge.
        private var edges: (side: CGFloat, pane: CGFloat) { (el("hide-sidebar").frame.maxX + 16, el("pane").frame.minX) }

        private func at(edge x: CGFloat) -> XCUICoordinate {
            app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: x, dy: app.frame.height * 0.6))
        }

        private func drag(edge x: CGFloat, by way: CGFloat) {
            at(edge: x).press(forDuration: 0.05, thenDragTo: at(edge: x + way), withVelocity: .slow, thenHoldForDuration: 0.2)
        }

        func testALongChatNeverJumpsOnTheWayUp() async throws {
            try XCTSkipUnless(wide)
            executionTimeAllowance = 300
            landscape()
            let billing = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.silent)
            try await uneven(billing, "Billing web")
            try await launch()
            openChat("Billing web")
            see(said("Billing web, note 30."))
            try await climbsAndReturns(billing, "Billing web")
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
        try await broker.coordinator(Scenarios.silent)
        let wanted = "Fix the currency rounding first."
        try await broker.chat(p, wanted)
        for i in 1...30 { try await broker.chat(p, "Note \(i) on the release checklist.") }
        try await launch()
        openChat("Billing web")
        see(said("Note 30"))
        XCTAssertFalse(said(wanted).exists && said(wanted).isHittable, "the chat opens at its end")

        try await finds(wanted, in: p)
        tap("side-machines")
        gone(el("composer"))
        try await finds(wanted, in: p)
    }

    private func finds(_ wanted: String, in project: String) async throws {
        app.typeKey("k", modifierFlags: .command)
        let field = el("palette-field")
        see(field)
        typeChecked(field, "currency")
        tap("palette-message")
        gone(el("palette"))
        see(el("composer"))
        try await stays(at: wanted, in: project)
    }

    func testAnotherLongChatOpensAtItsEnd() async throws {
        try XCTSkipUnless(wide)
        landscape()
        let names = ["Billing web", "Docs site"]
        for name in names {
            let p = try await broker.project(name)
            try await broker.coordinator(Scenarios.silent)
            try await uneven(p, name)
        }
        try await launch()
        for turn in 1...6 {
            let name = names[turn % 2]
            openChat(name)
            let last = said("\(name), note 30.")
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
            XCTAssertTrue(projectRow("Billing web").isHittable, "with nothing open Escape does nothing")

            tap("open-threads")
            see(el("pane"))
            app.typeKey("k", modifierFlags: .command)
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
