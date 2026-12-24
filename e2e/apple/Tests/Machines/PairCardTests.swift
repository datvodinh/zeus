import XCTest

/// The Inbox's card of a machine that wants to join: it shows the code the machine printed, and its yes is confirmed and
/// sent at once, with no Undo.
final class PairCardTests: AppCase {
    func testTheCardShowsTheCodeAndAddsTheMachineAtOnce() async throws {
        try await broker.onboarded()
        let sc = try await broker.do(["setupCodeCreate": ["name": "card-box", "role": "computer"]])
        let code = (sc["setupCode"] as? JSON)?["code"] as? String ?? ""
        try await broker.pair(code, name: "card-box")
        try await eventually("the machine asks", 60) { try await !self.broker.approvals().isEmpty }
        try await launch()
        openInbox()
        see(el("approval-detail"), 30)
        see(text("card-box"))
        see(el("fingerprint"))
        // The owner's passkey is on the stack's side: confirm there, as Face ID would.
        try await broker.stepUp()
        tap("approve")
        try await eventually("approved", 30) { try await self.broker.approvals().isEmpty }
        XCTAssertFalse(el("toast-action").exists, "a new machine's yes has no Undo")
        see(el("inbox-clear"))
    }
}
