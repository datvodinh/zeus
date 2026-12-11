import XCTest

/// The Inbox's pair card (security-hardening P1.5): it shows the fingerprint the computer printed, and Approve
/// confirms and sends at once, with no undo hold.
final class PairCardTests: AppCase {
    func testThePairCardShowsTheFingerprintAndApprovesWithStepUp() async throws {
        try await broker.onboarded()
        let sc = try await broker.do(["setupCodeCreate": ["name": "card-box", "role": "computer"]])
        let code = (sc["setupCode"] as? JSON)?["code"] as? String ?? ""
        try await broker.pair(code, name: "card-box")
        try await eventually("the pair card", 60) { try await !self.broker.approvals().isEmpty }
        try await launch()
        openInbox()
        let row = el("inbox-row")
        see(row, 30)
        row.tap()
        see(el("fingerprint"))
        XCTAssertTrue(el("fingerprint").label.hasPrefix("Fingerprint "), el("fingerprint").label)
        see(el("fingerprint-hint"))
        // The owner's passkey is on the stack's side: confirm there, as Face ID would.
        try await broker.stepUp()
        tap("approve")
        try await eventually("approved", 30) { try await self.broker.approvals().isEmpty }
        XCTAssertFalse(el("toast-action").exists, "a pair card has no Undo")
    }
}
