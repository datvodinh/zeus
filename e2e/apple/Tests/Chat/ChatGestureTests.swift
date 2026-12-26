import XCTest

/// iPhone: the chat's everyday gestures (design system, Holding, swiping and scrolling): it opens at its end, the arrow
/// leads back there and says New for a message alone, a swipe to the right replies, a draft is kept, and a held message
/// opens the system's menu, which a touch beside it closes.
final class ChatGestureTests: AppCase {
    private let last = "Note 20"

    /// Billing web's chat, open on twenty notes nobody answers: two screens of them, with the last one at the end.
    @discardableResult
    private func openNotes() async throws -> String {
        try XCTSkipIf(wide)
        let billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.silent)
        for i in 1...20 {
            try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
        }
        try await launch()
        openChat("Billing web")
        see(said(last), 30)
        gone(el("tail"), 30)
        return billing
    }

    func testTheArrowGoesBackToTheEndAndASwipeReplies() async throws {
        let billing = try await openNotes()
        XCTAssertTrue(said(last).isHittable, "a long chat opens at its end")
        XCTAssertFalse(el("scroll-to-bottom").exists, "the arrow is up over a chat at its end")

        drag(0.3, 0.8)
        drag(0.3, 0.8)
        let arrow = el("scroll-to-bottom")
        see(arrow, 10)
        XCTAssertEqual(arrow.frame.midX, app.frame.midX, accuracy: 2, "the arrow sits in the middle")
        tap("scroll-to-bottom")
        gone(arrow, 10)
        XCTAssertTrue(said(last).isHittable, "one tap reaches the end")

        let note = said(last)
        let start = note.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.5))
        start.press(forDuration: 0.05, thenDragTo: start.withOffset(CGVector(dx: 140, dy: 0)))
        see(el("reply-chip"), 10)
        XCTAssertTrue(el("reply-chip").label.contains(last), "the line over the box shows the message; it says \(el("reply-chip").label)")

        try await broker.coordinator(Scenarios.coordinator)
        try await broker.chat(billing, "Read it and say nothing.")
        see(said("Read it and say nothing."))
        drag(0.3, 0.8)
        drag(0.3, 0.8)
        see(arrow, 10)
        try await Task.sleep(for: .seconds(6))
        XCTAssertEqual(arrow.label, "Scroll to Bottom", "an agent that only stopped working is called new")
        try await broker.chat(billing, "And one more.")
        try await eventually("a message came, and the arrow says \(arrow.label)", 10) { arrow.label == "New, Scroll to Bottom" }
    }

    func testADraftIsKeptAndAHeldMessageOpensItsMenu() async throws {
        try await openNotes()
        type("composer", "Half a thought")
        keyboardAway()
        tab("Projects")
        openChat("Billing web")
        see(el("composer"))
        XCTAssertTrue((el("composer").value as? String ?? "").contains("Half a thought"), "the draft is gone")

        let note = said(last)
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
        try await openedAtItsEnd("the chat")
        XCTAssertEqual(noted("slid"), [], "messages slid to their places while the chat opened")
        try await climbsAndReturns(billing, "Billing web")
    }

    private func drag(_ from: CGFloat, _ to: CGFloat) {
        let o = app.coordinate(withNormalizedOffset: .zero)
        let h = app.frame.height
        o.withOffset(CGVector(dx: 200, dy: h * from)).press(forDuration: 0.05, thenDragTo: o.withOffset(CGVector(dx: 200, dy: h * to)))
        Thread.sleep(forTimeInterval: 1)
    }
}
