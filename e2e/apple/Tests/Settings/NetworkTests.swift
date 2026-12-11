import XCTest

/// Settings > Network: a host added saves at once as the broker keeps it, an entry that is not a host shows the
/// broker's line and keeps its text, Remove takes a host off, and Only Listed Hosts saves.
final class NetworkTests: AppCase {
    func testBlockedHostsAndOnlyListedHosts() async throws {
        try await broker.onboarded()
        try await launch()
        openSettings()
        tap("go-network")
        type("add-host", "*.Tracker.io\n")
        try await eventually("the broker keeps the pattern") { try await network()["blocked"] as? [String] == ["*.tracker.io"] }
        see(el("blocked-host"))

        type("add-host", "ftp://files.acme.com")
        tap("add-host-save")
        see(el("add-host-error"))
        XCTAssertEqual(el("add-host-error").label, "ftp://files.acme.com is not a host")
        let blocked = try await network()["blocked"] as? [String]
        XCTAssertEqual(blocked, ["*.tracker.io"])

        let remove = app.buttons["Remove *.tracker.io"].firstMatch
        see(remove)
        remove.tap()
        try await eventually("the list is empty") { (try await network()["blocked"] as? [String] ?? []).isEmpty }

        press(app.switches["only-listed-hosts"].firstMatch)
        try await eventually("Only Listed Hosts is on") { try await network()["onlyListedHosts"] as? Bool == true }
    }

    private func network() async throws -> [String: Any] {
        (try await broker.settings()["network"] as? [String: Any]) ?? [:]
    }
}
