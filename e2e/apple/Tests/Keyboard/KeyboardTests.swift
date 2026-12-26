import XCTest

/// The keyboard on the iPad and the Mac: Command F finds in the chat, the number keys answer a question, and Up in an
/// empty message box edits your last message. Needs the simulator's hardware keyboard (spike S2).
final class KeyboardTests: AppCase {
    func testFindInChat() async throws {
        try await start()
        send("Fix the currency rounding first.")
        see(said("Noted."), 60)
        send("Check the checkout tests")
        send("Currency is the slow one")
        see(said("Currency is the slow one"))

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
        see(said("Currency is the slow one"))
    }

    func testNumberKeysAnswer() async throws {
        try await start()
        send("which account for refunds?")
        see(said("Which Stripe account is canonical for refunds?"), 60)

        // In the field for your own words the key types the digit and the question stays open.
        type("question-text", "2")
        XCTAssertEqual(el("question-text").value as? String, "2")
        XCTAssertFalse(el("question-undo").exists)
        app.typeKey(.delete, modifierFlags: [])

        // Outside a field it is the second answer: a click on the feed's empty edge takes the caret away.
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.25, dy: 0.4)).tap()
        try await Task.sleep(for: .milliseconds(500))
        app.typeKey("2", modifierFlags: [])
        see(el("question-undo"))
        see(el("question-answered"))
        see(text("Using"), 40)
        see(text("acct_9Qa"))
    }

    func testUpEditsTheLastMessage() async throws {
        try await start()
        send("Keep the old handler for Safari")
        see(said("Keep the old handler for Safari"))
        see(said("Noted."), 60)

        // With words in the box Up moves the caret and edits nothing.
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
        see(said("Keep the old handler for Edge"), 20)
        see(el("message-marks"))
    }

    private func start() async throws {
        try XCTSkipUnless(wide)
        landscape()
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
    }

    private func count(_ want: String, _ why: String = "", file: StaticString = #filePath, line: UInt = #line) {
        let p = NSPredicate(format: "label == %@", want)
        let r = XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: p, object: el("find-count"))], timeout: 10)
        if r != .completed { XCTFail("find-count is \(el("find-count").label), not \(want). \(why)", file: file, line: line) }
    }
}
