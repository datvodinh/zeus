import XCTest

/// The keyboard on the iPad and the Mac: Command F finds in the chat, the number keys answer a question, and Up in an
/// empty composer edits your last message. Needs the simulator's hardware keyboard (spike S2).
final class KeyboardTests: AppCase {
    func testFindInChat() async throws {
        try XCTSkipUnless(wide)
        try await seedChat()
        try await launch()
        openChat("Billing web")
        send("Fix the currency rounding first.")
        see(text("Noted."), 60)
        send("Check the checkout tests")
        send("Currency is the slow one")
        see(message("Currency is the slow one"))

        app.typeKey("f", modifierFlags: .command)
        see(el("find-bar"))
        el("find-field").typeText("currency")
        count("2 of 2")
        app.typeKey(.return, modifierFlags: .shift)
        count("1 of 2")
        app.typeKey("g", modifierFlags: .command)
        count("2 of 2")
        app.typeKey("g", modifierFlags: .command)
        count("1 of 2", "next past the newest wraps to the oldest")
        tap("find-previous")
        count("2 of 2")

        el("find-field").typeText(" nowhere")
        count("No matches")
        app.typeKey(.escape, modifierFlags: [])
        gone(el("find-bar"))
        see(el("composer"))
        see(message("Currency is the slow one"))
    }

    func testNumberKeysAnswer() async throws {
        try XCTSkipUnless(wide)
        try await seedChat()
        try await launch()
        openChat("Billing web")
        send("which account for refunds?")
        see(text("Which Stripe account is canonical for refunds?"), 60)

        // In the composer the key types the digit and the question stays open.
        el("composer").tap()
        app.typeKey("2", modifierFlags: [])
        XCTAssertTrue((el("composer").value as? String ?? "").hasSuffix("2"))
        XCTAssertFalse(el("question-undo").exists)
        app.typeKey(.delete, modifierFlags: [])

        unfocus()
        app.typeKey("2", modifierFlags: [])
        see(el("question-undo"))
        see(text("Using"), 30)
        see(text("acct_9Qa"))
        see(el("question-answered"))
    }

    func testUpEditsTheLastMessage() async throws {
        try XCTSkipUnless(wide)
        try await seedChat()
        try await launch()
        openChat("Billing web")
        send("Keep the old handler for Safari")
        see(message("Keep the old handler for Safari"))
        see(text("Noted."), 60)

        // With words in the composer Up moves the caret and edits nothing.
        type("composer", "Also")
        app.typeKey(.upArrow, modifierFlags: [])
        XCTAssertFalse(el("editing-chip").exists)
        XCTAssertEqual(el("composer").value as? String, "Also")
        el("composer").typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 4))

        app.typeKey(.upArrow, modifierFlags: [])
        see(el("editing-chip"))
        XCTAssertEqual(el("composer").value as? String, "Keep the old handler for Safari")
        app.typeKey(.escape, modifierFlags: [])
        gone(el("editing-chip"))

        app.typeKey(.upArrow, modifierFlags: [])
        see(el("editing-chip"))
        el("composer").typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 6) + "Edge")
        tap("send")
        see(message("Keep the old handler for Edge"), 20)
        see(el("message-marks"))
    }

    private func seedChat() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
    }

    private func message(_ words: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'you-message' OR identifier == 'coordinator-message'"))
            .containing(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
    }

    private func count(_ want: String, _ why: String = "", file: StaticString = #filePath, line: UInt = #line) {
        let p = NSPredicate(format: "label == %@", want)
        let r = XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: p, object: el("find-count"))], timeout: 10)
        if r != .completed { XCTFail("find-count is \(el("find-count").label), not \(want). \(why)", file: file, line: line) }
    }

    /// Takes the focus out of the composer: a tap on the feed's empty edge, as on the boards.
    private func unfocus() {
        el("chat-feed").coordinate(withNormalizedOffset: CGVector(dx: 0.02, dy: 0.2)).tap()
        #if os(iOS)
            Thread.sleep(forTimeInterval: 0.5)
        #endif
    }
}
