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
        try await eventually("the chat's last line stands over the box", 6) {
            let (tail, box) = (self.el("tail").frame, self.el("composer").frame)
            return tail.maxY <= box.minY && tail.maxY > box.minY - 120
        }

        chip.tap()
        try await eventually("the keyboard closes", 6) { !self.keyboardUp }
        XCTAssertFalse(el("thread-feed").waitForExistence(timeout: 2), "the touch that closed the keyboard also opened the thread")
        XCTAssertTrue((el("composer").value as? String ?? "").contains("a draft"), "the draft is gone")
        try await eventually("the box folds to one row", 6) { !under() }
        openThread(chip)
    }
}
