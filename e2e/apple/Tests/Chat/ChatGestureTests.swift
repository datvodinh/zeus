import XCTest

/// iPhone: the chat's everyday gestures (design system, Holding, swiping and scrolling): scrolled up, the arrow takes
/// you back to the end; a message swiped right is replied to; what you were writing is still there when you come
/// back; a held message opens the system's menu; pulling the chat down scrolls it and never closes it.
final class ChatGestureTests: ShotCase {
    func testScrollBackSwipeToReplyDraftsAndHold() async throws {
        try XCTSkipIf(wide)
        let billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        for i in 1...10 {
            try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
            try await Task.sleep(for: .milliseconds(250))
        }
        try await launch()
        openChat("Billing web")
        see(text("Note 10"), 30)
        let note = all("you-message").matching(NSPredicate(format: "label CONTAINS %@", "Note 10")).firstMatch

        drag(0.3, 0.85)
        drag(0.3, 0.85)
        see(el("composer"))
        see(el("scroll-to-bottom"), 10)
        let middle = (el("composer-plus").frame.minX + el("send").frame.maxX) / 2
        XCTAssertEqual(el("scroll-to-bottom").frame.midX, middle, accuracy: 6, "the button sits in the middle")
        XCTAssertEqual(el("scroll-to-bottom").frame.width, 44, accuracy: 1)
        shot("ScrollToBottom")
        tap("scroll-to-bottom")
        gone(el("scroll-to-bottom"), 10)
        XCTAssertTrue(note.isHittable, "one tap reaches the last message")

        // Flicked up and still gliding, the arrow takes the tap at once (Dat, 2026-12-21: it "only works when I
        // completely stop").
        drag(0.3, 0.85)
        drag(0.3, 0.85)
        see(el("scroll-to-bottom"), 10)
        app.swipeDown(velocity: .fast)
        el("scroll-to-bottom").coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        gone(el("scroll-to-bottom"), 10)
        XCTAssertTrue(note.isHittable, "a tap while the feed glides reaches the last message")
        see(note)
        let start = note.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.5))
        start.press(forDuration: 0.05, thenDragTo: start.withOffset(CGVector(dx: 140, dy: 0)))
        see(el("reply-chip"), 10)
        see(all("reply-chip").matching(NSPredicate(format: "label CONTAINS %@", "Note 10")).firstMatch, 5)
        XCTAssertFalse(text("Replying to yourself").exists, "the card shows the message, not words about it")
        shot("ReplyCard")

        type("composer", "Half a thought")
        hideKeyboard()
        tab("Projects")
        openChat("Billing web")
        XCTAssertTrue((el("composer").value as? String ?? "").contains("Half a thought"), "the draft is gone")

        hideKeyboard()
        // The reply card and the draft make the composer tall: bring the note up from behind it before holding it.
        if !note.isHittable { drag(0.45, 0.65) }
        note.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.25)).press(forDuration: 0.9)
        see(el("message-reply"))
        see(app.buttons["👍"].firstMatch)
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.06)).tap()
        gone(el("message-reply"))
    }

    private func drag(_ from: CGFloat, _ to: CGFloat) {
        let o = app.coordinate(withNormalizedOffset: .zero)
        let h = app.frame.height
        o.withOffset(CGVector(dx: 200, dy: h * from)).press(forDuration: 0.05, thenDragTo: o.withOffset(CGVector(dx: 200, dy: h * to)))
        Thread.sleep(forTimeInterval: 1)
    }
}
