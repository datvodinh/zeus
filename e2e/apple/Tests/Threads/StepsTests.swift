import XCTest

/// A computer thread's steps (contract 15): each computer action is a row in the thread; tapping one shows the screen
/// as it was in the screen's place, with its label and why, and Live goes back to the live screen.
final class StepsTests: AppCase {
    func testTappingAStepShowsTheScreenAsItWasAndLiveGoesBack() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen steps")
        openThread(el("thread-chip"))
        see(el("live-screen"), 150)

        let click = all("step-computer").matching(NSPredicate(format: "label CONTAINS %@", "Click (300, 230)")).firstMatch
        see(click, 60)
        see(all("step-computer").matching(NSPredicate(format: "label CONTAINS %@", "Look at the screen")).firstMatch)
        press(click)
        see(el("step-look"))
        see(el("step-picture"), 30)
        XCTAssertTrue(el("step-look-words").label.contains("focus the field"))
        if !wide { gone(el("open-screen")) }

        tap("step-live")
        gone(el("step-look"))
        if !wide { see(el("open-screen")) }
    }
}
