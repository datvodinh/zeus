import XCTest

/// iPhone: a touch outside the message box while the keyboard is up closes the keyboard, keeps the draft and does
/// nothing else, also in a chat whose first message was just sent. The next touch acts as usual.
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

        chip.tap()
        try await eventually("the keyboard closes", 6) { !self.keyboardUp }
        XCTAssertFalse(el("thread-feed").waitForExistence(timeout: 2), "the touch that closed the keyboard also opened the thread")
        XCTAssertTrue((el("composer").value as? String ?? "").contains("a draft"), "the draft is gone")
        openThread(chip)
    }
}
