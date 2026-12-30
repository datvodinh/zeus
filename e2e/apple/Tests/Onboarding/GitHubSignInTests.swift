import XCTest

/// The first page of a broker with GitHub sign-in: GitHub leads, and every other way in stays below it.
final class GitHubSignInTests: AppCase {
    override var gitHubSignIn: Bool { true }
    override var mail: Bool { false }

    func testGitHubLeadsThenThePasskeyThenARecoveryCode() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false)
        see(el("signin"))
        let ways = ["github", "passkey-signin", "use-recovery-code"]
        for way in ways { see(el(way)) }
        let tops = ways.map { el($0).frame.minY }
        XCTAssertEqual(tops, tops.sorted(), "\(ways)")
    }

    func testSigningOutBringsTheSignInWindowBack() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        tap("open-settings")
        tap("sign-out")
        see(el("signin"))
        see(el("github"))
        gone(el("open-settings"))
        // XCTest also finds the hidden line for a refusal, which has no words until there is one.
        let refusal = all("error").matching(NSPredicate(format: "label != ''")).firstMatch
        XCTAssertFalse(refusal.exists, "the window comes back with its greeting")
    }
}
