#if os(macOS)
    import XCTest

    /// A Mac run: the sidebar and the pane, and pictures of the app's window alone, named M<board>.
    class MacCase: ShotCase {
        override var wide: Bool { true }

        override func shot(_ board: String) {
            Thread.sleep(forTimeInterval: 1.2)
            let a = XCTAttachment(screenshot: app.windows.firstMatch.screenshot())
            a.name = "M" + board
            a.lifetime = .keepAlways
            add(a)
        }

        /// Waits for an element without failing the test, so a run still brings back its later pictures.
        @discardableResult
        func wait(_ id: String, _ timeout: TimeInterval = 20) -> Bool { el(id).waitForExistence(timeout: timeout) }
    }

    /// The Mac boards (zeus/design-system/mac/mac-spec.md), named as on the page.
    final class MacShotsTests: MacCase {
        func testFirstRunAndNewProject() async throws {
            try XCTSkipUnless(shots)
            try await broker.onboarded()
            try await launch()
            see(el("first-run"))
            shot("first")
            tap("new-project")
            wait("new-project-sheet")
            shot("newproj")
        }

        func testChatOverviewAndThread() async throws {
            try XCTSkipUnless(shots)
            try await seed()
            let prod = try await broker.project("Payments")
            try await broker.machine("prod-01")
            try await launch()
            openChat("Billing web")
            send("start: push the branch")
            see(needsYou(), 60)
            try await broker.chat(prod, "start: push the branch")
            try await eventually("two approvals wait", 60) { try await self.broker.approvals().count >= 2 }
            shot("chat")
            if !el("overview").exists { tap("open-threads") }
            wait("overview")
            shot("ov")
            if app.segmentedControls.buttons["Files"].firstMatch.exists {
                panelTab("Files")
                wait("files-empty", 10)
                shot("ovfiles")
                panelTab("Threads")
            }
            press(threadLink())
            wait("thread-feed")
            shot("thread")
            if el("thread-capsule").exists {
                tap("thread-capsule")
                if wait("plan-panel", 5) { shot("plan") }
            }
            app.typeKey("k", modifierFlags: .command)
            if wait("palette-field", 5) {
                el("palette-field").typeText("start")
                wait("palette-message", 5)
                shot("search")
                app.typeKey(.escape, modifierFlags: [])
            }
            tap("side-inbox")
            wait("inbox-list")
            shot("inbox")
        }

        func testSchedulesAndMachines() async throws {
            try XCTSkipUnless(shots)
            try await seed()
            let p = try await broker.project("Ops")
            try await broker.machine("build-01", hostScripts: true)
            let ok = try await broker.schedule(p, "Nightly backup", run: "echo backup-ok")
            let bad = try await broker.schedule(p, "Refresh the cache", run: "echo warming && exit 3", cron: "0 * * * *")
            try await broker.scheduleAct(ok, "run_now")
            try await broker.scheduleAct(bad, "run_now")
            try await broker.agent("claude-code", machines: ["linux-02"])
            try await broker.credential("STRIPE_KEY")
            try await launch()
            see(el("project-row"))
            tap("side-schedules")
            wait("agenda-failed", 90)
            shot("sched")
            tap("side-machines")
            wait("machine-card")
            shot("mach")
            tap("account-menu")
            shot("account")
        }
    }
#endif
