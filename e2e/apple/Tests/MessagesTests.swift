import XCTest

/// iPhone: hold a message for its menu (contract 19): react, reply, edit, forward, and delete with Undo.
final class MessagesTests: AppCase {
    private func chat(state: String? = nil) async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch(state: state)
        openChat("Billing web")
    }

    private func hold(_ words: String) {
        let message = said(words)
        guard see(message) else { return }
        message.press(forDuration: 0.9)
        settled(el("message-reply"))
    }

    func testReactAndReply() async throws {
        try await chat()
        send("Keep the old handler for Safari")
        see(said("Noted."), 60)
        hold("Keep the old handler")
        app.buttons["👍"].firstMatch.tap()
        gone(el("message-reply"))
        see(el("reaction"))
        XCTAssertEqual(el("reaction").label, "👍, yours")

        hold("Noted.")
        tap("message-reply")
        see(el("reply-chip"))
        send("Also check Firefox")
        see(el("quoted-reply"), 20)
        gone(el("reply-chip"))
    }

    func testEdit() async throws {
        try await chat()
        send("Keep the old handler for Safari")
        see(said("Noted."), 60)
        hold("Keep the old handler")
        tap("message-edit")
        see(el("editing-chip"))
        let field = el("composer")
        field.coordinate(withNormalizedOffset: CGVector(dx: 0.98, dy: 0.8)).tap()
        skipKeyboardIntro()
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 6) + "Edge")
        tap("send")
        see(said("Keep the old handler for Edge"), 20)
        see(el("message-marks"))
        XCTAssertEqual(el("message-marks").label, "Edited")
        gone(el("editing-chip"))
    }

    func testForwardToAThread() async throws {
        try await chat()
        send("start: fix the double submit")
        see(threadLink(), 60)
        send("Keep the old handler for Edge")
        hold("Keep the old handler for Edge")
        tap("message-forward")
        tap("forward-thread")
        gone(el("forward-sheet"))
        see(el("message-marks"), 20)
        XCTAssertTrue(el("message-marks").label.hasPrefix("Forwarded to"), el("message-marks").label)
    }

    func testDeleteWithUndoAndHoldAThreadsName() async throws {
        try await chat()
        send("start: fix the double submit")
        see(threadLink(), 60)
        send("Also check Firefox")
        hold("Also check Firefox")
        tap("message-delete")
        tap("undo-delete")
        hold("Also check Firefox")
        tap("message-delete")
        see(el("deleted-message"))
        gone(el("deleted-message"), 30)
        XCTAssertFalse(said("Also check Firefox").exists)

        still(threadLink())
        threadLink().press(forDuration: 0.9)
        tap("hold-open-thread")
        see(el("thread-feed"), 20)
    }

    /// The Outbox: a message whose answer was lost is not sent again once the chat shows it (contract v1.67).
    func testAMessageWhoseAnswerIsLostIsSentOnce() async throws {
        try await chat(state: "unanswered")
        send("Only once, please")
        see(said("Only once, please"), 30)
        // Past both retries (one second, then two).
        try await Task.sleep(for: .seconds(5))
        XCTAssertEqual(app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "Only once, please")).count, 1)
        XCTAssertFalse(el("post-failed").exists)
    }
}
