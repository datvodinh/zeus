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
}
