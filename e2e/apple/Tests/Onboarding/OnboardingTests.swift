import XCTest

/// First run: the owner's page with and without the setup link, the email claim, a passkey or its recovery codes, the
/// first machine, its agents and the first project; Not Now into the app, and Getting started on Projects.
final class OnboardingTests: AppCase {
    override var claims: Bool { true }

    func testClaimWithTheSetupLinkEmailCodeMachineAgentsAndFirstProject() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        see(el("claim-passkey"))
        XCTAssertLessThan(el("claim-passkey").frame.minY, el("use-email").frame.minY, "a passkey is offered first")
        tap("use-email")
        type("email", "dana@example.com")
        tap("email-start")
        let code = try await broker.mailCode("dana@example.com")
        type("code", code)
        tap("email-finish")

        // An email claim owes the passkey step; Not on This Device shows the recovery codes once.
        see(el("add-passkey-step"))
        tap("no-passkey")
        see(el("recovery-codes"))
        tap("codes-saved")

        // One command with its code; the machine checks in and waits for its yes.
        see(el("pair"))
        try await broker.signIn("dana@example.com")
        tap("add-first-machine")
        let command = try await pairCommand()
        try await broker.pair(command, name: "linux-02", scenario: Scenarios.worker)
        try await letIn()
        see(el("pair-online"), 60)
        tap("pair-done")

        // Agents sign in on the machines, never here: the page says who is there.
        see(el("connect"))
        see(el("first-claude-code"))
        tap("continue")
        see(el("new-project-sheet"))
        see(el("coordinator-row"))
        type("project-name", "Billing web")
        try await startProject()
        see(el("composer"))
        try await eventually("onboarded") { try await broker.settings()["onboarded"] as? Bool == true }
        let names = try await broker.projectNames()
        XCTAssertEqual(names, ["Billing web"])
        let kinds = try await broker.credentials().compactMap { $0["kind"] as? String }
        XCTAssertFalse(kinds.contains("github_token"), "\(kinds)")
    }

    func testNotNowEndsTheFirstRunAndProjectsSaysWhatIsLeft() async throws {
        try await launch()
        // The owner signed up with a passkey, so the first run starts at the machine.
        see(el("pair"))
        tap("skip")
        try await eventually("onboarded") { try await broker.settings()["onboarded"] as? Bool == true }

        // Claimed, a passkey and the stand-in GitHub's App are done; a machine and a project are left.
        see(el("getting-started"))
        for key in ["gs-claim", "gs-passkey", "gs-github"] {
            see(el(key))
            XCTAssertEqual(el(key).value as? String, "Done", key)
        }
        tap("gs-computer")
        see(el("add-machine-sheet"))
        _ = try await pairCommand()
    }

    func testGettingStartedOnceDismissedStaysGone() async throws {
        cookie = try await broker.owner()
        try await broker.onboarded()
        try await launch()
        see(el("getting-started"))
        tap("gs-dismiss")
        gone(el("getting-started"))
        app.terminate()
        try await launch(keepCache: true)
        see(el("first-run"))
        try await Task.sleep(for: .seconds(2))
        XCTAssertFalse(el("getting-started").exists)
    }

    func testWithoutTheSetupLinkTheBrokerSaysItHasNoOwnerAndOffersNoSignIn() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false)
        see(el("no-owner"))
        XCTAssertEqual(el("setup-link-command").label, "mise run setup-link")
        XCTAssertFalse(el("claim-passkey").exists)
        XCTAssertFalse(el("use-email").exists)
    }

    func testAWrongCodeIsRefused() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        tap("use-email")
        type("email", "dana@example.com")
        tap("email-start")
        _ = try await broker.mailCode("dana@example.com")
        type("code", "000000")
        tap("email-finish")
        see(el("email-error"))
        XCTAssertFalse(el("add-passkey-step").exists)
    }
}
