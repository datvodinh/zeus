import XCTest

/// Screens captured for design review against the boards. Runs only with E2E_SHOTS=1; each picture is a
/// kept attachment named after its board (P for iPhone, D for iPad).
class ShotCase: AppCase {
    var shots: Bool { ProcessInfo.processInfo.environment["E2E_SHOTS"] == "1" }

    func shot(_ board: String) {
        Thread.sleep(forTimeInterval: 1.2)
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = (wide ? "D" : "P") + board
        a.lifetime = .keepAlways
        add(a)
    }

    func back() {
        let b = app.navigationBars.buttons.firstMatch
        if b.exists { b.tap() }
    }

    func dismissSheet() {
        #if os(iOS)
        app.swipeDown(velocity: .fast)
        #endif
        Thread.sleep(forTimeInterval: 0.8)
    }

    func landscape() {
        #if os(iOS)
        if wide { XCUIDevice.shared.orientation = .landscapeLeft }
        #endif
    }

    func allowNotifications() {
        #if os(iOS)
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 4) { allow.tap() }
        #endif
    }

    func seed() async throws {
        _ = try await broker.project("Billing web")
        _ = try await broker.project("Docs site")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
    }
}

final class ShotsTests: ShotCase {
    func testWork() async throws {
        try XCTSkipUnless(shots)
        try await seed()
        landscape()
        try await launch()
        if !wide { shot("Projects") }
        openChat("Billing web")
        shot("Chat")
        send("start: push the branch")
        see(el("approval-pointer"), 60)
        let chip = el("thread-chip")
        see(chip)
        chip.tap()
        see(el("thread-feed"))
        shot("Thread")
        if !wide, el("toggle-details").exists {
            tap("toggle-details")
            shot("Details")
            dismissSheet()
        }
        if wide {
            let threads = app.staticTexts["Threads"].firstMatch
            if threads.exists { threads.tap(); shot("Threads") }
            openChat("Billing web")
        } else {
            back()
        }
        see(el("composer"))
        shot("ChatSent")

        openInbox()
        see(el("inbox-row"))
        shot("Approvals")
        if !wide { el("inbox-row").tap() }
        see(el("approval-detail"))
        shot(wide ? "ApprovalDetail" : "ApprovalDev")
    }

    func testFleet() async throws {
        try XCTSkipUnless(shots)
        try await seed()
        landscape()
        try await launch()
        if wide {
            tap("side-machines")
            see(el("machine-card"))
            shot("Computers")
            el("machine-card").tap()
            shot("Computer")
            tap("side-agents")
            shot("Agents")
            tap("side-credentials")
            shot("Credentials")
            tap("side-settings")
            shot("Settings")
            openChat("Billing web")
            tap("new-project")
            see(el("new-project-sheet"))
            shot("NewProject")
        } else {
            openSettings()
            shot("Settings")
            tap("go-machines")
            see(el("machine-card"))
            shot("Machines")
            el("machine-card").tap()
            shot("Machine")
            back()
            back()
            tap("go-agents")
            shot("Agents")
            back()
            tap("go-credentials")
            shot("Credentials")
            back()
            app.tabBars.buttons["Library"].tap()
            shot("Library")
            app.tabBars.buttons["Projects"].tap()
            app.tabBars.buttons["Projects"].tap()
            tap("new-project-phone")
            see(el("new-project-sheet"))
            shot("NewProject")
        }
    }
}

final class OnboardingShotsTests: ShotCase {
    override var claims: Bool { true }

    func testOnboarding() async throws {
        try XCTSkipUnless(shots)
        landscape()
        try await launch(signedIn: false, setup: true)
        shot("Welcome")
        tap("welcome-continue")
        if el("email-option").exists { shot("SignIn"); tap("email-option") }
        type("email", "dana@example.com")
        shot(el("email-option").exists ? "SignInEmail" : "SignIn")
        tap("email-start")
        let code = try await broker.mailCode("dana@example.com")
        type("code", code)
        shot("SignInCode")
        tap("email-finish")
        if !el("connect").waitForExistence(timeout: 5), el("email-finish").exists { el("email-finish").tap() }
        see(el("connect"))
        allowNotifications()
        shot("Connect")
        tap(el("skip").exists ? "skip" : "continue")
        see(el("command"))
        shot("Pair")
    }
}
