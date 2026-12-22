import XCTest

/// A failed check ends its test at once (Stop, in AppCase.swift): the first failure is held for tearDown and the ones
/// after it are dropped, the plain helpers do nothing more and the throwing ones end the test.
final class StopTests: AppCase {
    func testAFailedCheckStopsTheHelpersAndOnlyTheFirstFailureIsKept() async throws {
        // While the test is stopped XCTest hears of no failure, so every answer is checked after it is cleared.
        let start = Date()
        let held = Stop.keep(XCTIssue(type: .assertionFailure, compactDescription: "first"))
        let stopped = Stop.on
        let seen = see(XCUIApplication().buttons["no such button"], 30)
        var ended = false
        do { try await eventually("never", 30) { false } } catch is Stop.Stopped { ended = true }
        let dropped = Stop.keep(XCTIssue(type: .assertionFailure, compactDescription: "second"))
        let told = Stop.told()
        let late = Stop.keep(XCTIssue(type: .assertionFailure, compactDescription: "after tearDown"))
        Stop.clear()

        XCTAssertTrue(held)
        XCTAssertTrue(stopped)
        XCTAssertFalse(seen)
        XCTAssertTrue(ended)
        XCTAssertLessThan(Date().timeIntervalSince(start), 5)
        XCTAssertTrue(dropped)
        XCTAssertEqual(told?.issue.compactDescription, "first")
        XCTAssertFalse(late)
        XCTAssertFalse(Stop.on)
    }
}
