import XCTest

/// iPhone: the chat's everyday gestures (design system, Holding, swiping and scrolling). A long chat opens at its end;
/// scrolled up, the arrow takes you back there; a message swiped right is replied to; what you were writing is still
/// there when you come back; a held message opens the system's menu, and a touch beside it closes it.
final class ChatGestureTests: AppCase {
    /// Billing web's chat, open on ten notes and their answers: more than a screen of them.
    private func openNotes() async throws {
        try XCTSkipIf(wide)
        let billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        for i in 1...10 {
            try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
            try await Task.sleep(for: .milliseconds(250))
        }
        try await launch()
        openChat("Billing web")
        see(said("Note 10"), 30)
        gone(el("tail"), 30)
    }

    func testTheArrowGoesBackToTheEndAndASwipeReplies() async throws {
        try await openNotes()
        XCTAssertTrue(said("Note 10").isHittable, "a long chat opens at its end")
        XCTAssertFalse(el("scroll-to-bottom").exists, "the arrow is up over a chat at its end")

        drag(0.3, 0.8)
        drag(0.3, 0.8)
        let arrow = el("scroll-to-bottom")
        see(arrow, 10)
        XCTAssertEqual(arrow.frame.midX, app.frame.midX, accuracy: 2, "the arrow sits in the middle")
        tap("scroll-to-bottom")
        gone(arrow, 10)
        XCTAssertTrue(said("Note 10").isHittable, "one tap reaches the end")

        let note = said("Note 10")
        let start = note.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.5))
        start.press(forDuration: 0.05, thenDragTo: start.withOffset(CGVector(dx: 140, dy: 0)))
        see(el("reply-chip"), 10)
        XCTAssertTrue(el("reply-chip").label.contains("Note 10"), "the line over the box shows the message; it says \(el("reply-chip").label)")
    }

    func testADraftIsKeptAndAHeldMessageOpensItsMenu() async throws {
        try await openNotes()
        type("composer", "Half a thought")
        keyboardAway()
        tab("Projects")
        openChat("Billing web")
        see(el("composer"))
        XCTAssertTrue((el("composer").value as? String ?? "").contains("Half a thought"), "the draft is gone")

        let note = said("Note 10")
        if !note.isHittable { drag(0.45, 0.65) }
        note.press(forDuration: 0.9)
        see(el("message-reply"))
        see(app.buttons["👍"].firstMatch)
        app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: 24, dy: app.frame.height * 0.72)).tap()
        gone(el("message-reply"))
        XCTAssertTrue(el("chat-feed").exists, "the touch that closed the menu left the chat open")
    }

    func testALongChatStandsAtItsEndAtOnceAndNeverJumpsOnTheWayUp() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        let billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.silent)
        try await uneven(billing, "Billing web")
        try await launch()
        openChat("Billing web")
        see(said("Billing web, note 30."), 30)
        try await eventually("the app's probe noted how the chat opened", 10) { self.opened() != nil }
        let opened = try XCTUnwrap(opened())
        XCTAssertLessThanOrEqual(opened.late, 100, "for \(opened.late) ms the chat stood up to \(opened.off) points away from its end")
        XCTAssertEqual(noted("slid"), [], "messages slid to their places while the chat opened")
        try await climbsAndReturns(billing, "Billing web")
    }

    /// How long after it showed the feed still stood away from its end, and how far.
    private func opened() -> (late: Int, off: Int)? {
        let words = (noted("opens").last ?? "").split(separator: " ").compactMap { Int($0) }
        return words.count == 3 ? (words[1], words[2]) : nil
    }

    /// What the app's probe noted (DEBUG).
    private func noted(_ what: String) -> [String] {
        el("chrome-log").label.split(separator: ";").map(String.init).filter { $0.contains(" \(what) ") }
    }

    private func drag(_ from: CGFloat, _ to: CGFloat) {
        let o = app.coordinate(withNormalizedOffset: .zero)
        let h = app.frame.height
        o.withOffset(CGVector(dx: 200, dy: h * from)).press(forDuration: 0.05, thenDragTo: o.withOffset(CGVector(dx: 200, dy: h * to)))
        Thread.sleep(forTimeInterval: 1)
    }
}
