import XCTest

/// Add and Edit Connection on iPhone: a name, what it is for, values as variable and value, and the hosts they are used
/// with. Edit changes them, and a value left empty keeps the one stored. What the broker refuses saves nothing.
final class ConnectionTests: ShotCase {
    private func connection(_ name: String) async throws -> JSON? {
        try await broker.credentials().first { $0["kind"] as? String == "connection" && $0["name"] as? String == name }
    }

    private func keys(_ c: JSON?) -> [String: String] {
        Dictionary(((c?["keys"] as? [JSON]) ?? []).map { ($0["key"] as? String ?? "", $0["hint"] as? String ?? "") }) { a, _ in a }
    }

    private func openAddConnection() async throws {
        try await broker.onboarded()
        try await launch()
        openMachines("credentials")
        tap("add-credential")
        see(el("add-connection"))
        XCTAssertFalse(el("type-connection").exists, "Add offers no type: everything stored is a connection")
    }

    func testAddThenEditAConnection() async throws {
        try XCTSkipIf(wide)
        // Adding, editing and a scope change took three to four and a half minutes on a loaded runner.
        executionTimeAllowance = 300
        try await openAddConnection()
        XCTAssertFalse(el("sheet-primary").isEnabled, "nothing typed yet")
        type("conn-name", "stripe")
        type("conn-description", "Stripe, test mode")
        type("conn-key", "STRIPE_API_KEY")
        type("conn-secret", "sk_test_e2e_00004242")
        type("conn-hosts", "api.stripe.com")
        tap("sheet-primary")
        XCTAssertFalse(app.buttons["Lease Length"].exists, "the last step is the computers only")
        tap("sheet-primary")
        try await eventually("the connection is stored") {
            let c = try await self.connection("stripe")
            return c?["description"] as? String == "Stripe, test mode" && c?["hosts"] as? [String] == ["api.stripe.com"]
                && self.keys(c) == ["STRIPE_API_KEY": "4242"]
        }
        see(el("conn-about"))
        shot("ConnectionAdded")

        // Edit: a second value and a second host; the first value is left empty, so it keeps the one stored.
        tap("conn-edit")
        see(el("edit-connection"))
        let keep = "Keep \u{2022}\u{2022}\u{2022}\u{2022}4242"
        let kept = app.secureTextFields.matching(NSPredicate(format: "placeholderValue == %@ OR value == %@", keep, keep)).firstMatch
        XCTAssertTrue(kept.waitForExistence(timeout: 10), "the stored value's placeholder")
        // At the end of what is there: a tap in the middle of the field puts the caret before it.
        let about = el("conn-description")
        about.coordinate(withNormalizedOffset: CGVector(dx: 0.97, dy: 0.5)).tap()
        about.typeText(", refunds")
        tap("conn-add-value")
        let key = all("conn-key").element(boundBy: 1)
        see(key)
        key.tap()
        key.typeText("STRIPE_WEBHOOK_SECRET")
        let secret = all("conn-secret").element(boundBy: 1)
        secret.tap()
        secret.typeText("whsec_e2e_000009f00")
        type("conn-hosts", " files.stripe.com")
        shot("ConnectionEdit")
        tap("sheet-primary")
        var stored = ""
        try await eventually("the edit is stored and the first value kept; stored: \(stored)") {
            let c = try await self.connection("stripe")
            stored = "\(c?["description"] ?? "-") \(c?["hosts"] ?? "-") \(self.keys(c))"
            return c?["description"] as? String == "Stripe, test mode, refunds"
                && c?["hosts"] as? [String] == ["api.stripe.com", "files.stripe.com"]
                && self.keys(c) == ["STRIPE_API_KEY": "4242", "STRIPE_WEBHOOK_SECRET": "9f00"]
        }

        // Who can use it: a scope change keeps the hosts (it once sent none, and the broker refused it).
        app.swipeUp()
        tap("scope-machines")
        XCTAssertFalse(app.buttons["Lease Length"].exists)
        button("Save").tap()
        try await eventually("the scope is stored and the hosts and values kept") {
            let c = try await self.connection("stripe")
            return c?["hosts"] as? [String] == ["api.stripe.com", "files.stripe.com"] && self.keys(c).count == 2
        }
    }

    func testRefusals() async throws {
        try XCTSkipIf(wide)
        try await openAddConnection()
        type("conn-name", "stripe")
        type("conn-description", "Stripe, test mode")
        type("conn-key", "STRIPE_API_KEY")
        type("conn-secret", "sk_test_e2e_00004242")
        // Hosts are optional: with a name, what it is for and a value, Continue is on.
        XCTAssertTrue(el("sheet-primary").isEnabled, "a connection with no host can be saved")
        // A URL is not a host name: the broker says so, and nothing is saved.
        type("conn-hosts", "https://api.stripe.com")
        tap("sheet-primary")
        tap("sheet-primary")
        see(el("conn-error"))
        XCTAssertTrue(el("conn-error").label.contains("is not a host name"), el("conn-error").label)
        let saved = try await connection("stripe")
        XCTAssertNil(saved, "a refused connection is not stored")
        shot("ConnectionRefused")
        button("Back").tap()
        // A variable the broker would refuse: the sheet says how to write one before anything is sent.
        tap("conn-add-value")
        let second = all("conn-key").element(boundBy: 1)
        second.tap()
        second.typeText("STRIPE-KEY")
        see(text("A variable is capitals, digits and _, like STRIPE_API_KEY."))
        XCTAssertFalse(el("sheet-primary").isEnabled)
    }
}
