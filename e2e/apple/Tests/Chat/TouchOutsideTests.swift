import XCTest

/// iPhone: while you write the box is two rows and the chat's end stands over it. A touch outside closes the keyboard,
/// folds the box to one row with the draft in it and does nothing else, also in a chat whose first message was just
/// sent. The next touch acts as usual.
final class TouchOutsideTests: AppCase {
    func testATouchOutsideClosesTheKeyboardKeepsTheDraftAndOpensNothing() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix Safari checkout", keyboardStays: true)
        let chip = threadLink()
        see(chip, 60)
        type("composer", "a draft")
        try XCTSkipUnless(keyboardUp, "this simulator shows no software keyboard")
        let under = { self.el("composer-plus").frame.minY >= self.el("composer").frame.maxY - 1 }
        try await eventually("the box is two rows while you write", 6) { under() }
        try await eventually("the chat's end stands over the box", 6) {
            let (last, box) = (chip.frame, self.el("composer").frame)
            return last.maxY <= box.minY && last.maxY > box.minY - 200
        }

        chip.tap()
        try await eventually("the keyboard closes", 6) { !self.keyboardUp }
        XCTAssertFalse(el("thread-feed").waitForExistence(timeout: 2), "the touch that closed the keyboard also opened the thread")
        XCTAssertTrue((el("composer").value as? String ?? "").contains("a draft"), "the draft is gone")
        try await eventually("the box folds to one row", 6) { !under() }

        // The same once the feed stood there before the keyboard came up.
        tap("composer")
        try await eventually("the keyboard comes up again", 6) { self.keyboardUp }
        try await eventually("the chat's end stands over the box again", 6) { chip.frame.maxY <= self.el("composer").frame.minY }
        chip.tap()
        try await eventually("the keyboard closes again", 6) { !self.keyboardUp }
        XCTAssertFalse(el("thread-feed").waitForExistence(timeout: 2), "the touch that closed the keyboard again also opened the thread")
        openThread(chip)
    }

    func testTheBoxStandsOverTheKeyboardAlsoAfterThePlusWasOpen() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
        see(el("chat-feed"))
        tap("composer")
        try XCTSkipUnless(app.keyboards.firstMatch.waitForExistence(timeout: 6), "this simulator shows no software keyboard")
        let first = try await low()
        keyboardAway()
        openPlus()
        tap("sheet-close")
        gone(el("attach-sheet"))
        tap("composer")
        try await eventually("the keyboard comes up again", 6) { self.keyboardUp }
        let again = try await low()
        XCTAssertEqual(again, first, accuracy: 1, "the box stands lower once the plus was open")
        XCTAssertGreaterThan(app.keyboards.firstMatch.frame.minY - again, 10, "the keyboard covers the box's lower edge")
    }

    /// The lower edge of the box's buttons, once it stands still.
    private func low() async throws -> CGFloat {
        var last: CGFloat = 0
        try await eventually("the box stands still", 10) {
            let was = last
            last = self.el("dictate").frame.maxY
            return was == last && last > 0
        }
        return last
    }
}
