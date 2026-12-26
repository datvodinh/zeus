import XCTest

/// The screen steps of a thread (contract 15): one line in the thread opens them as rows; tapping one opens it in
/// place, with the screen as it was and why the step was taken.
final class StepsTests: AppCase {
    func testTappingAStepOpensTheScreenAsItWasInItsRow() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen steps")
        openThread(el("thread-chip"))
        see(el("open-screen"), 150)
        let click = all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "Clicked at 300, 230")).firstMatch
        let line = el("calls-line")
        see(line, 60)
        if !click.waitForExistence(timeout: 5) { press(line) }
        see(click, 60)
        see(all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "Looked at the screen")).firstMatch)
        press(click)
        see(el("call-page"))
        see(el("step-picture"), 30)
        see(said("focus the field"))
        press(click)
        gone(el("call-page"))
    }
}
