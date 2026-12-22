import XCTest

/// iPhone: hold a message for its menu (contract 19, design system 44 to 48): react, reply, edit, forward, and delete
/// with five seconds of Undo. Each step is a design-review board.
final class MessagesTests: ShotCase {
    func testHoldReactAndReply() async throws {
        try XCTSkipIf(wide)
        try await seed()
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        see(text("On it."), 60)
        send("Keep the old handler for Safari")
        let mine = message("Keep the old handler")
        see(mine)
        hideKeyboard()

        hold(mine)
        shot("HoldYourMessage")
        app.buttons["👍"].firstMatch.tap()
        gone(el("message-reply"))
        see(el("reaction"))
        shot("Reactions")

        hold(message("Noted."))
        shot("HoldAnAgentsMessage")
        tap("message-reply")
        see(el("reply-chip"))
        shot("Replying")
        send("Also check Firefox")
        see(el("quoted-reply"), 20)
        hideKeyboard()
        shot("Replied")
    }

    func testHoldAndEdit() async throws {
        try XCTSkipIf(wide)
        try await seed()
        try await launch()
        openChat("Billing web")
        send("Keep the old handler for Safari")
        see(message("Keep the old handler"))
        hideKeyboard()

        hold(message("Keep the old handler"))
        tap("message-edit")
        see(el("editing-chip"))
        let field = el("composer")
        field.tap()
        skipKeyboardIntro()
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 6))
        field.typeText("Edge")
        shot("Editing")
        tap("send")
        see(message("Keep the old handler for Edge"), 20)
        see(el("message-marks"))
        hideKeyboard()
        shot("Edited")
    }

    func testHoldAndForward() async throws {
        try XCTSkipIf(wide)
        try await seed()
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        see(text("On it."), 60)
        send("Keep the old handler for Edge")
        see(message("Keep the old handler for Edge"), 20)
        hideKeyboard()

        hold(message("Keep the old handler for Edge"))
        tap("message-forward")
        see(el("forward-sheet"))
        shot("ForwardTo")
        let target = el("forward-thread")
        see(target, 20)
        target.tap()
        gone(el("forward-sheet"))
        // Alone on its line, the mark is read as the whole marks row.
        let forwarded = app.descendants(matching: .any).matching(
            NSPredicate(format: "(identifier == 'forwarded-to' OR identifier == 'message-marks') AND label BEGINSWITH 'Forwarded to'")
        ).firstMatch
        see(forwarded, 20)
        shot("Forwarded")
    }

    func testHoldDeleteWithUndoAndOpenAThread() async throws {
        try XCTSkipIf(wide)
        try await seed()
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        see(text("On it."), 60)
        send("Also check Firefox")
        see(message("Also check Firefox"), 20)
        hideKeyboard()

        hold(message("Also check Firefox"))
        tap("message-delete")
        see(el("deleted-message"))
        // Undo lasts five seconds: the board waits for the second delete, which is kept.
        tap("undo-delete")
        see(message("Also check Firefox"))
        hold(message("Also check Firefox"))
        tap("message-delete")
        see(el("deleted-message"))
        shot("Deleted")
        gone(el("deleted-message"), 20)
        XCTAssertFalse(message("Also check Firefox").exists)

        let link = threadLink()
        see(link, 20)
        link.press(forDuration: 0.9)
        see(el("hold-open-thread"))
        see(el("thread-peek"))
        shot("HoldThreadLink")
        tap("hold-open-thread")
        see(el("thread-feed"), 20)
    }

    /// The Outbox: a message whose answer was lost is not sent again once the chat shows it (contract v1.67).
    func testAMessageWhoseAnswerIsLostIsSentOnce() async throws {
        try XCTSkipIf(wide)
        try await seed()
        try await launch(state: "unanswered")
        openChat("Billing web")
        send("Only once, please")
        see(message("Only once, please"), 30)
        // Past both retries (one second, then two).
        try await Task.sleep(for: .seconds(5))
        let mine = app.descendants(matching: .any).matching(identifier: "you-message")
            .containing(NSPredicate(format: "label CONTAINS %@", "Only once, please"))
        XCTAssertEqual(mine.count, 1)
        XCTAssertFalse(app.staticTexts["Not sent"].exists)
    }

    private func message(_ words: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'you-message' OR identifier == 'coordinator-message'"))
            .containing(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
    }

    private func hold(_ e: XCUIElement) {
        see(e)
        e.press(forDuration: 0.9)
        see(el("message-reply"))
    }
}
