import XCTest

/// A new connection and its page on iPhone: a name, what it is for, values as variable and value, and the hosts they are
/// used with. On its page each part saves by itself, and a value keeps the one stored until you type another. What the
/// broker refuses saves nothing. One test a step: on a hosted Mac the typing alone takes minutes, and a test has four.
final class ConnectionTests: AppCase {
    private func connection(_ name: String) async throws -> JSON? {
        try await broker.credentials().first { $0["kind"] as? String == "connection" && $0["name"] as? String == name }
    }

    private func keys(_ c: JSON?) -> [String: String] {
        Dictionary(((c?["keys"] as? [JSON]) ?? []).map { ($0["key"] as? String ?? "", $0["hint"] as? String ?? "") }) { a, _ in a }
    }

    private func newConnection() async throws {
        try await broker.onboarded()
        try await launch()
        openMachines("connections")
        tap("add-connection")
        see(el("add-credential-sheet"))
    }

    private func stripe() async throws {
        try await broker.onboarded()
        try await broker.do([
            "credentialSet": [
                "kind": "connection", "name": "stripe", "description": "Stripe, test mode",
                "values": [["key": "STRIPE_API_KEY", "value": "sk_test_e2e_00004242"]], "hosts": ["api.stripe.com"]
            ]
        ])
        try await launch()
        openMachines("connections")
        tap("connection-row")
        see(el("connection-detail"))
        see(el("conn-about"))
    }

    func testAddAConnection() async throws {
        try XCTSkipIf(wide)
        try await newConnection()
        XCTAssertFalse(el("sheet-primary").isEnabled, "nothing typed yet")
        type("cred-name", "stripe")
        type("conn-description", "Stripe, test mode")
        type("conn-key", "STRIPE_API_KEY")
        type("conn-secret", "sk_test_e2e_00004242")
        type("conn-hosts", "api.stripe.com")
        tap("sheet-primary")
        try await eventually("the connection is stored") {
            let c = try await self.connection("stripe")
            return c?["description"] as? String == "Stripe, test mode" && c?["hosts"] as? [String] == ["api.stripe.com"]
                && self.keys(c) == ["STRIPE_API_KEY": "4242"]
        }
        see(el("connection-detail"))
        see(el("conn-about"))
    }

    func testAnotherValueAndAnotherHostKeepTheRest() async throws {
        try XCTSkipIf(wide)
        try await stripe()
        tap("conn-add-value")
        see(el("value-sheet"))
        type("conn-key", "STRIPE_WEBHOOK_SECRET")
        type("conn-secret", "whsec_e2e_000009f00")
        tap("sheet-primary")
        gone(el("value-sheet"))
        type("conn-hosts", "files.stripe.com\n")
        try await eventually("both values and both hosts are stored") {
            let c = try await self.connection("stripe")
            return c?["hosts"] as? [String] == ["api.stripe.com", "files.stripe.com"]
                && self.keys(c) == ["STRIPE_API_KEY": "4242", "STRIPE_WEBHOOK_SECRET": "9f00"]
        }
    }

    func testABadHostIsRefused() async throws {
        try XCTSkipIf(wide)
        try await newConnection()
        type("cred-name", "stripe")
        type("conn-description", "Stripe, test mode")
        type("conn-key", "STRIPE_API_KEY")
        type("conn-secret", "sk_test_e2e_00004242")
        // A host is optional since the run holds the values itself (contract v1.79): Save is on without one.
        XCTAssertTrue(el("sheet-primary").isEnabled, "a connection needs no host")
        // A URL with a path is not a host name: the broker says so, and nothing is saved.
        type("conn-hosts", "bad host/name")
        tap("sheet-primary")
        see(text("is not a host name"))
        let saved = try await connection("stripe")
        XCTAssertNil(saved, "a refused connection is not stored")
    }

    func testABadVariableIsCaughtBeforeItIsSent() async throws {
        try XCTSkipIf(wide)
        try await newConnection()
        type("cred-name", "stripe")
        type("conn-description", "Stripe")
        type("conn-secret", "sk_test")
        // A variable the broker would refuse: the sheet says how to write one before anything is sent.
        type("conn-key", "STRIPE-KEY")
        see(text("like STRIPE_API_KEY"))
        XCTAssertFalse(el("sheet-primary").isEnabled)
    }
}
