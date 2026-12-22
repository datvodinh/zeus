import XCTest

/// Temporary: what a failed check costs. Each test fails early and would then run for minutes if nothing ended it.
final class ProbeTests: AppCase {
    func testAFailedSeeEndsAtTheNextBrokerCall() async throws {
        try await launch()
        see(el("no-such-thing"), 3)
        tap("no-such-thing-either")
        gone(el("composer"))
        _ = try await broker.projectNames()
        try await Task.sleep(for: .seconds(150))
    }

    func testAFailedRawTapEndsAtEventually() async throws {
        try await launch()
        el("no-such-thing").tap()
        see(el("nor-this"))
        try await eventually("never") { false }
        try await Task.sleep(for: .seconds(150))
    }

    func testEventuallyTimesOutAndEnds() async throws {
        try await launch()
        try await eventually("never true", 3) { false }
        try await Task.sleep(for: .seconds(150))
    }

    func testOnlyPlainHelpersAfterAFailure() async throws {
        try await launch()
        XCTFail("first")
        for _ in 0..<20 {
            see(el("x"))
            tap("y")
            gone(el("z"))
        }
        el("raw").tap()
        XCTAssertTrue(el("raw2").label.isEmpty)
    }

    func testPassesAfterAFailedOne() async throws {
        try await launch()
        see(el("open-account"))
    }
}
