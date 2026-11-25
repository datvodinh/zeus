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

    func hideKeyboard() {
        #if os(iOS)
        // iPad's software keyboard has its own hide key (named differently across releases); iPhone's goes with a swipe.
        let keys = app.keyboards.buttons.matching(NSPredicate(format: "label CONTAINS[c] 'keyboard' AND NOT (label CONTAINS[c] 'next')"))
        if app.keyboards.count > 0, keys.count > 0 { keys.element(boundBy: keys.count - 1).tap() }
        if app.keyboards.count > 0 {
            let feed = app.scrollViews.containing(.any, identifier: "feed").firstMatch
            (feed.exists ? feed : app.scrollViews.firstMatch).swipeDown(velocity: .fast)
        }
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
        try await broker.machine("linux-02", repos: ["acme/billing-web", "acme/docs"])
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
            openChat("Billing web")
            projectPage("Threads")
            see(el("threads-grid"))
            shot("Threads")
            projectPage("Chat")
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
            openSettings()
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
            tab("Library")
            shot("Library")
            tab("Projects")
            tab("Projects")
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
        tap("add-claude")
        type("token", "sk-ant-oat01-test-token-0000")
        tap("sheet-primary")
        see(el("connected"))
        tap("connect-github")
        type("github-token", "ghp_test0000000000000000000000000000")
        all("sheet-primary").allElementsBoundByIndex.last { $0.isHittable }?.tap()
        try await eventually("GitHub is connected") { self.all("connected").count >= 2 }
        gone(text("GitHub connected"), 10)
        shot("Connect")
        tap("continue")
        see(el("command"))
        shot("Pair")
    }
}

/// The agent activity boards: thinking, a live turn, waiting on you, failed and done, from one project.
final class ActivityShotsTests: ShotCase {
    static let coordinator = #"""
    {"rules":[
     {"match":["chat.message","start: done"],"steps":[{"mcp":"start_thread","args":{"title":"Fix Safari checkout","goal":"start: done","needs":{"kind":"code"}}}]},
     {"match":["chat.message","start: crash"],"steps":[{"mcp":"start_thread","args":{"title":"Check Edge and Firefox","goal":"start: crash","needs":{"kind":"code"}}}]},
     {"match":["chat.message","start: think"],"steps":[{"mcp":"start_thread","args":{"title":"Reconcile invoices","goal":"start: think","needs":{"kind":"code"}}}]},
     {"match":["chat.message","start: live"],"steps":[{"mcp":"start_thread","args":{"title":"Patch pay.ts","goal":"start: live","needs":{"kind":"code"}}}]},
     {"match":["chat.message","start: wait"],"steps":[{"mcp":"start_thread","args":{"title":"Merge the fix","goal":"start: wait","needs":{"kind":"code"}}}]},
     {"match":[""],"steps":[{"text":"noted"}]}
    ]}
    """#

    static let worker = #"""
    {"rules":[
     {"match":["start: done"],"steps":[
       {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"now"},{"text":"Open the PR","state":"todo"}]}},
       {"think":"Safari fires touchend then click. The touchend handler disables the button, so click never submits."},
       {"text":"Reproduced. WebKit fires `touchend` and `click`. The first disables the button, so the second, which submits, is dropped."},
       {"tool":"Bash","input":{"command":"echo '40 passed'","description":"Run the checkout tests"}},
       {"tool":"Write","input":{"file_path":"pay.ts","content":"btn.addEventListener('pointerup', submit, { once: true })\n"}},
       {"text":"Both tests pass now. The handler listens to `pointerup` once, so the ghost click never reaches `submit`."},
       {"mcp":"report_output","args":{"kind":"pr","name":"PR #486","url":"https://example.com/pr/486"}},
       {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"done"},{"text":"Open the PR","state":"done"}]}},
       {"text":"Fixed. Pay now submits once in Safari, Edge and Firefox."}]},
     {"match":["start: crash"],"steps":[
       {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Check Edge and Firefox","state":"now"},{"text":"Open the PR","state":"todo"}]}},
       {"text":"Checkout loads in Edge 131. Trying Pay now with the test card."},
       {"tool":"Bash","input":{"command":"echo 'edge ok'","description":"Open Edge"}},
       {"fail":"linux-02 went offline"}]},
     {"match":["start: think"],"steps":[
       {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"now"},{"text":"Fix the handler","state":"todo"},{"text":"Check Edge and Firefox","state":"todo"},{"text":"Open the PR","state":"todo"}]}},
       {"think":"Looking at the refund export."},{"sleep_ms":200000}]},
     {"match":["start: live"],"steps":[
       {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"done"},{"text":"Check Edge and Firefox","state":"now"},{"text":"Open the PR","state":"todo"}]}},
       {"think":"Safari fires touchend then click."},
       {"text":"Reproduced. WebKit fires `touchend` and `click`. The first disables the button, so the second, which submits, is dropped."},
       {"tool":"Bash","input":{"command":"echo 'pnpm test checkout: 40 passed'","description":"Run the checkout tests"}},
       {"tool":"Write","input":{"file_path":"pay.ts","content":"btn.addEventListener('pointerup', submit, { once: true })\n"}},
       {"text":"Patched the handler to listen to `pointerup` once. Running the checkout tests, then Safari end to end."},
       {"tool":"Bash","input":{"command":"sleep 200; echo done","description":"Safari end to end"}},
       {"text":"never"}]},
     {"match":["start: wait"],"steps":[
       {"text":"Both tests pass now. The PR is ready. Merging needs your approval."},
       {"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Merge PR #486"}},
       {"text":"Merged."}]},
     {"match":[""],"steps":[{"text":"Okay."}]}
    ]}
    """#

    func openThread(_ title: String) {
        let chip = all("thread-chip").matching(NSPredicate(format: "label CONTAINS %@", title)).firstMatch
        see(chip, 60)
        chip.tap()
        see(el("thread-feed"))
    }

    func testActivity() async throws {
        try XCTSkipUnless(shots)
        let pid = try await broker.project("Billing web")
        landscape()
        try await launch()
        openChat("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        for t in ["start: done", "start: crash", "start: think", "start: live", "start: wait"] {
            try await broker.chat(pid, t)
            try await Task.sleep(for: .seconds(2))
        }

        openThread("Reconcile invoices")
        see(el("activity-line"), 30)
        shot("ThreadThinking")
        backToChat()

        openThread("Patch pay.ts")
        see(el("output-peek"), 60)
        shot("ThreadLive")
        if !wide {
            print("RECORD:ThreadLive")
            try await Task.sleep(for: .seconds(6))
        }
        backToChat()

        openThread("Merge the fix")
        see(el("approval-pointer"), 60)
        send("Also check Firefox on Windows.")
        hideKeyboard()
        shot("ThreadWaiting")
        backToChat()

        openThread("Check Edge and Firefox")
        see(el("failure"), 60)
        shot("ThreadFailed")
        backToChat()

        openThread("Fix Safari checkout")
        see(el("done-line"), 60)
        shot("ThreadDone")
    }

    func backToChat() {
        if wide {
            openChat("Billing web")
        } else {
            back()
            see(el("composer"))
        }
    }
}
