import XCTest

/// A thread's start (design system 67): a long brief from the coordinator shows six lines with Show more, Show less
/// folds it again, and a short brief is whole with no button. A long note the coordinator sends later folds the same.
/// In the chat, what the coordinator sent threads is one "Sent to" row under its answer (design system 62).
final class ThreadBriefTests: ShotCase {
    private static var coordinator: String {
        let goal = (1...14).map { "Step \($0): read what the checkout does on Safari and write down each place it differs." }
            .joined(separator: "\\n\\n")
        let start = #"{"mcp":"post_message","args":{"text":"On it."}},{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":""#
        let note = (1...14).map { "Check \($0): drag with one finger, pinch with two, and write down what the orbits did." }
            .joined(separator: "\\n\\n")
        let tell = #"{"mcp":"message_thread","args":{"thread":"{{last.thread}}","text":""#
        let two = #"""
            {"match":["chat.message","start: two"],"steps":[{"mcp":"post_message","args":{"text":"On it. I'll split this in two."}},
            {"mcp":"start_thread","args":{"title":"Test the gestures","goal":"start: gestures","needs":{"kind":"code"}}},
            {"mcp":"message_thread","args":{"thread":"{{last.thread}}","text":"Please test **drag** and pinch in headless Chrome, then publish again."}},
            {"mcp":"start_thread","args":{"title":"Plan the Kyoto trip","goal":"start: trip","needs":{"kind":"code"}}},
            {"mcp":"message_thread","args":{"thread":"{{last.thread}}","text":"Retry the publish of the trip planner."}},
            {"mcp":"post_message","args":{"text":"I've asked both threads to test and publish. **solar-system** is live."}}]},
            """#
        return """
            {"rules":[
             \(two)
             {"match":["chat.message","start: note"],"steps":[\(start){{env.text}}","needs":{"kind":"code"}}},\(tell)\(note)"}}]},
             {"match":["chat.message","start: long"],"steps":[\(start)\(goal)","needs":{"kind":"code"}}}]},
             {"match":["chat.message","start:"],"steps":[\(start){{env.text}}","needs":{"kind":"code"}}}]},
             {"match":["thread.idle"],"steps":[{"mcp":"post_message","args":{"text":"{{env.name}} is done."}}]},
             {"match":["New event"],"steps":[{"sleep_ms":1}]}
            ]}
            """
    }

    private static let worker = #"{"rules":[{"match":["Check 1:"],"steps":[{"text":"Checked."}]},{"match":["start:"],"steps":[{"text":"Read it. Nothing differs."}]}]}"#

    private func chip(_ title: String) -> XCUIElement {
        let named = NSPredicate(format: "(identifier == 'thread-chip' OR identifier == 'connector') AND label CONTAINS %@", title)
        return app.buttons.matching(named).firstMatch
    }

    func testALongBriefFoldsAndAShortOneIsWhole() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await launch()
        openChat("Billing web")
        send("start: long brief")
        see(text("is done."), 120)
        hideKeyboard()
        openThread(chip("start: long brief"))
        see(el("thread-brief"), 30)
        let more = el("brief-more")
        see(more)
        // The words' height, from under the label to the button: the bubble's own frame takes in the words cut away.
        let words = { more.frame.minY - self.el("bubble-label").frame.maxY }
        let folded = words()
        if shots { shot("ThreadBriefFolded") }
        XCTAssertEqual(more.label, "Show more")
        XCTAssertLessThan(folded, 240, "a long brief is cut to six lines")
        XCTAssertTrue(el("thread-start-line").isHittable, "the start is on screen with its brief folded")

        more.tap()
        try await eventually("Show more opens the whole brief") { words() > folded + 200 }
        if shots { shot("ThreadBriefOpen") }
        XCTAssertEqual(el("brief-more").label, "Show less")
        XCTAssertTrue(text("Step 14").exists, "the brief's last line is there")

        // The button is at the end of the open brief, which may be a scroll away.
        for _ in 0..<4 where !el("brief-more").isHittable { el("thread-feed").swipeUp() }
        el("brief-more").tap()
        try await eventually("Show less folds it again") { abs(words() - folded) < 2 }
        XCTAssertEqual(el("brief-more").label, "Show more")
        if wide { return }

        tap("thread-back")
        see(el("composer"))
        send("start: short")
        see(text("start: short is done."), 120)
        hideKeyboard()
        openThread(chip("start: short"))
        see(el("thread-brief"), 30)
        XCTAssertFalse(el("brief-more").exists, "a brief that fits has no Show more")
        if shots { shot("ThreadBriefShort") }
    }

    func testALongNoteFromTheCoordinatorFolds() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await launch()
        openChat("Billing web")
        send("start: note")
        see(text("is done."), 120)
        hideKeyboard()
        openThread(chip("start: note"))
        see(el("coordinator-note"), 30)
        let more = el("note-more")
        see(more)
        // The note's label is the nearest one above its button: the brief's bubble has a label too.
        let labels = all("bubble-label").allElementsBoundByIndex.filter { $0.frame.maxY <= more.frame.minY }
        let label = try XCTUnwrap(labels.max { $0.frame.maxY < $1.frame.maxY }, "the note has its label")
        let words = { more.frame.minY - label.frame.maxY }
        let folded = words()
        if shots { shot("ThreadNoteFolded") }
        XCTAssertEqual(more.label, "Show more")
        XCTAssertLessThan(folded, 240, "a long note is cut to six lines")

        more.tap()
        try await eventually("Show more opens the whole note") { words() > folded + 200 }
        XCTAssertEqual(el("note-more").label, "Show less")
        XCTAssertTrue(text("Check 14").exists, "the note's last line is there")
    }

    func testTheChatSaysWhereItSentEachMessage() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await launch()
        openChat("Billing web")
        send("start: two")
        let row = el("sent-to")
        see(row, 120)
        hideKeyboard()
        let capsules = row.descendants(matching: .any).matching(identifier: "relay-capsule")
        try await eventually("the turn's two messages share one Sent to row") { capsules.count == 2 }
        XCTAssertEqual(all("sent-to").count, 1, "one row a turn")
        XCTAssertLessThanOrEqual(text("asked both threads").frame.maxY, row.frame.minY + 1, "the row sits under the answer")
        XCTAssertFalse(el("relay-panel").exists, "a capsule is closed until it is tapped")
        if shots { shot("ChatSentTo") }

        capsules.element(boundBy: 0).tap()
        see(el("relay-panel"))
        XCTAssertTrue(text("headless Chrome").exists, "the panel shows what was sent")
        if shots { shot("ChatSentToOpen") }
        tap("relay-open-thread")
        see(el("coordinator-note"), 30)
        if shots { shot("ThreadNoteVoice") }
        guard shots else { return }

        app.terminate()
        try await launch(appearance: "light")
        openChat("Billing web")
        see(el("sent-to"), 60)
        hideKeyboard()
        shot("ChatSentToLight")
        el("sent-to").descendants(matching: .any).matching(identifier: "relay-capsule").element(boundBy: 0).tap()
        see(el("relay-panel"))
        shot("ChatSentToOpenLight")
    }
}
