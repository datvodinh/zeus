import XCTest

/// A computer thread's steps (contract 15): its computer actions are one line in the thread that opens them as rows;
/// tapping one opens it in place, with the screen as it was and why the step was taken.
final class StepsTests: AppCase {
    func testTappingAStepOpensTheScreenAsItWasInItsRow() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen steps")
        openThread(el("thread-chip"))
        see(el("live-screen"), 150)

        let line = all("calls-line").matching(NSPredicate(format: "label CONTAINS %@", "Ran 2 steps")).firstMatch
        see(line, 60)
        press(line)
        see(el("steps-card"))
        let click = all("step-computer").matching(NSPredicate(format: "label CONTAINS %@", "Clicked (300, 230)")).firstMatch
        see(click, 60)
        see(all("step-computer").matching(NSPredicate(format: "label CONTAINS %@", "Looked at the screen")).firstMatch)
        press(click)
        see(el("step-detail"))
        see(el("step-picture"), 30)
        XCTAssertTrue(text("focus the field").exists, "the step says why it was taken")
        XCTAssertFalse(el("step-look").exists, "the picture opens in the row, not in the screen's place")
        press(click)
        gone(el("step-detail"))
    }
}
