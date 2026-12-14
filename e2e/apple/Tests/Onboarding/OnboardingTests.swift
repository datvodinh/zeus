import XCTest

/// First run on the iPhone and the Mac: Welcome with and without the setup link, the email claim, Add a Passkey,
/// Connect, Pair and the first project; Skip on Pair into the app, and Getting started at the head of the Inbox.
final class OnboardingTests: AppCase {
    override var claims: Bool { true }

    func testClaimWithTheSetupLinkEmailCodeConnectPairAndFirstProject() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        tap("welcome-continue")
        type("email", "dana@example.com")
        tap("email-start")
        let code = try await broker.mailCode("dana@example.com")
        type("code", code)
        tap("email-finish")

        // An email claim owes the passkey step, step 2 of 5; Not on This Device shows the recovery codes once.
        see(el("add-passkey-step"))
        XCTAssertEqual(el("onb-step").label, "Step 2 of 5")
        tap("not-on-device")
        see(el("recovery-codes"))
        tap("codes-continue")
        XCTAssertEqual(el("onb-step").label, "Step 3 of 5")

        // Agents sign in on the workers, never here: the step only says how, and Continue is there at once.
        see(el("connect"))
        XCTAssertTrue(el("connect-how").label.contains("sign each agent in on that computer"), el("connect-how").label)
        // GitHub is the broker's App: its state, nothing to connect, and nothing stored.
        see(el("github-row"))
        see(el("connected"))
        XCTAssertTrue(el("connected").label.contains("Connected \u{00B7}"), el("connected").label)
        XCTAssertFalse(el("connect-github").exists)
        XCTAssertFalse(el("connect-claude-code").exists)
        XCTAssertTrue(el("continue").isEnabled)
        try await broker.signIn("dana@example.com")
        tap("continue")
        let kinds = try await broker.credentials().compactMap { $0["kind"] as? String }
        XCTAssertFalse(kinds.contains("github_token"), "\(kinds)")

        // Pair: one command with its code; the machine checks in and waits for approval.
        let cmd = el("command")
        see(cmd)
        XCTAssertTrue(cmd.label.contains("install.sh"), cmd.label)
        try await broker.pair(cmd.label, name: "linux-02", scenario: Scenarios.worker)
        see(el("approve-machine"), 90)
        tap("approve-agents")
        see(el("approve-agents-page"))
        XCTAssertTrue(el("approve-add").isHittable, "the buttons stay through the push to Agents")
        tap("back")
        see(el("approve-machine"))
        // The owner's passkey is on the stack's side: confirm there, as Face ID would.
        try await broker.stepUp()
        tap("approve-add")
        try await eventually("the machine is approved; on screen: \(screen())") { try await broker.machines().contains { $0["status"] as? String == "approved" } }
        see(el("continue"))
        XCTAssertFalse(el("command").exists, "only the computers and Continue after approval")
        tap("continue")

        // First project on one computer, then its chat.
        see(el("coordinator-row"))
        XCTAssertFalse(el("project-coordinator").exists)
        if ProcessInfo.processInfo.environment["E2E_SHOTS"] == "1" {
            try await Task.sleep(for: .seconds(1))
            let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
            a.name = "PNewProjectFirstRun"
            a.lifetime = .keepAlways
            add(a)
        }
        type("project-name", "Billing web")
        tap("make-repository")
        tap("create-project")
        see(el("composer"))
        try await eventually("onboarded") { try await broker.settings()["onboarded"] as? Bool == true }
        let names = try await broker.projectNames()
        XCTAssertEqual(names, ["Billing web"])
    }

    func testSkipOnPairFinishesOnboardingAndGettingStartedHeadsTheInbox() async throws {
        try await launch()
        // The owner signed up with a passkey, so onboarding starts at Connect, step 3 of 5, on the iPhone and the Mac.
        see(el("connect"))
        XCTAssertEqual(el("onb-step").label, "Step 3 of 5")
        tap("continue")
        see(el("pair"))
        tap("skip")
        try await eventually("onboarded") { try await broker.settings()["onboarded"] as? Bool == true }
        if wide { tap("side-inbox") } else { tab("Inbox") }

        // Claimed, a passkey and the stand-in GitHub's App are done; a computer and a project are left.
        let list = el("getting-started")
        see(list)
        see(text("Getting Started \u{00B7} 3 of 5"))
        XCTAssertEqual(el("gs-passkey").value as? String, "Done")
        tap("gs-computer")
        see(el("command"))
        XCTAssertTrue(el("command").label.contains("install.sh"), el("command").label)
    }

    func testGettingStartedOnceDismissedStaysGone() async throws {
        cookie = try await broker.owner()
        try await broker.onboarded()
        try await launch()
        if wide { tap("side-inbox") } else { tab("Inbox") }
        see(el("getting-started"))
        tap("gs-dismiss")
        gone(el("getting-started"))
        app.terminate()
        try await launch(keepCache: true)
        if wide { tap("side-inbox") } else { tab("Inbox") }
        try await Task.sleep(for: .seconds(2))
        XCTAssertFalse(el("getting-started").exists)
    }

    func testWithoutTheSetupLinkTheBrokerSaysItHasNoOwnerAndOffersNoSignIn() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false)
        see(el("no-owner"))
        XCTAssertEqual(el("setup-link-command").label, "mise run setup-link")
        XCTAssertFalse(el("email").exists)
        XCTAssertFalse(el("claim-passkey").exists)
        XCTAssertFalse(el("welcome-continue").exists)
    }

    func testWelcomeLeadsWithCreateAPasskey() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        see(el("claim-passkey"))
        XCTAssertTrue(el("welcome-about").label.contains("about to become its owner"), el("welcome-about").label)
        XCTAssertLessThan(el("claim-passkey").frame.minY, el("welcome-continue").frame.minY)
    }

    func testAWrongCodeIsRefused() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        tap("welcome-continue")
        type("email", "dana@example.com")
        tap("email-start")
        _ = try await broker.mailCode("dana@example.com")
        type("code", "000000")
        tap("email-finish")
        see(el("error"))
        XCTAssertFalse(el("connect").exists)
    }
}
