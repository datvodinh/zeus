import XCTest

/// A touch outside the message box (design system 67): the keyboard closes, the box folds back to one row with the
/// draft in it, and the touch does nothing else. The next touch acts as usual.
final class TouchOutsideTests: AppCase {
    func testATouchOutsideClosesTheKeyboardKeepsTheDraftAndOpensNothing() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", scenario: Scenarios.worker)
        try await launch()
        openChat("Billing web")
        send("start: fix Safari checkout")
        let chip = threadLink()
        see(chip, 60)

        type("composer", "a draft")
        try XCTSkipUnless(keyboardUp, "this simulator shows no software keyboard")
        let under = { self.el("composer-plus").frame.minY >= self.el("composer").frame.maxY - 1 }
        try await eventually("the box is two rows while you write", 6) { under() }

        chip.tap()
        try await eventually("the keyboard closes", 6) { !self.keyboardUp }
        XCTAssertFalse(el("thread-feed").waitForExistence(timeout: 2), "the touch that closed the keyboard also opened the thread")
        XCTAssertTrue((el("composer").value as? String ?? "").contains("a draft"), "the draft is gone")
        try await eventually("the box folds to one row", 6) { !under() }

        openThread(chip)
        see(el("thread-start-line"), 30)
    }
}
