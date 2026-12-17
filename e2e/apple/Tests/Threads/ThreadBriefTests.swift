import XCTest

/// A thread's start (design system 67): a long brief from the coordinator shows six lines with Show more, Show less
/// folds it again, and a short brief is whole with no button.
final class ThreadBriefTests: ShotCase {
    private static var coordinator: String {
        let goal = (1...14).map { "Step \($0): read what the checkout does on Safari and write down each place it differs." }
            .joined(separator: "\\n\\n")
        let start = #"{"mcp":"post_message","args":{"text":"On it."}},{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":""#
        return """
            {"rules":[
             {"match":["chat.message","start: long"],"steps":[\(start)\(goal)","needs":{"kind":"code"}}}]},
             {"match":["chat.message","start:"],"steps":[\(start){{env.text}}","needs":{"kind":"code"}}}]},
             {"match":["thread.idle"],"steps":[{"mcp":"post_message","args":{"text":"{{env.name}} is done."}}]},
             {"match":["New event"],"steps":[{"sleep_ms":1}]}
            ]}
            """
    }

    private static let worker = #"{"rules":[{"match":["start:"],"steps":[{"text":"Read it. Nothing differs."}]}]}"#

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
}
