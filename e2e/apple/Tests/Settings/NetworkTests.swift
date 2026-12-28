import XCTest

/// Settings > Approvals, Blocked websites: a host added saves at once as the broker keeps it, an entry that is not a host shows the
/// broker's line and keeps its text, its cross takes a host off, and Block every website saves.
final class NetworkTests: AppCase {
    func testBlockedHostsAndOnlyListedHosts() async throws {
        try await broker.onboarded()
        try await launch()
        openSettings()
        tap("go-approvals")
        reach(el("add-host"))
        type("add-host", "*.Tracker.io\n")
        try await eventually("the broker keeps the pattern") { try await network()["blocked"] as? [String] == ["*.tracker.io"] }
        see(el("blocked-host"))

        type("add-host", "ftp://files.acme.com\n")
        see(el("add-host-error"))
        XCTAssertEqual(el("add-host-error").label, "ftp://files.acme.com is not a host")
        XCTAssertEqual(el("add-host").value as? String, "ftp://files.acme.com", "what you typed stays to be changed")
        let blocked = try await network()["blocked"] as? [String]
        XCTAssertEqual(blocked, ["*.tracker.io"])

        let remove = app.buttons["Remove *.tracker.io"].firstMatch
        see(remove)
        remove.tap()
        try await eventually("the list is empty") { (try await network()["blocked"] as? [String] ?? []).isEmpty }

        reach(el("only-listed-hosts"))
        flip(el("only-listed-hosts"))
        try await eventually("Block every website is on") { try await network()["onlyListedHosts"] as? Bool == true }
    }

    private func network() async throws -> [String: Any] {
        (try await broker.settings()["network"] as? [String: Any]) ?? [:]
    }
}
