import XCTest

/// Recordings for the motion audit: each move on its own four seconds of video, in the light look.
final class MotionAuditTests: ShotCase {
    private func record(_ name: String, _ move: () -> Void) async throws {
        if !wide { print("RECORD:\(name)") }
        try await Task.sleep(for: .seconds(1.6))
        move()
        try await Task.sleep(for: .seconds(3.4))
    }

    func testEveryMove() async throws {
        try XCTSkipUnless(shots)
        executionTimeAllowance = 800
        let pid = try await broker.project("Billing web")
        try await broker.coordinator(PlanShotsTests.coordinator)
        try await broker.machine("linux-02", scenario: PlanShotsTests.worker)
        try await launch(appearance: "light")
        openChat("Billing web")
        send("start: plan")
        see(text("is rewriting the refunds page"), 60)
        hideKeyboard()
        shot("AuditChat")

        let relay = all("relay-sent").firstMatch
        see(relay)
        try await record("RelayOpen") { relay.tap() }
        shot("AuditRelayOpen")
        try await record("RelayClose") { relay.tap() }

        try await eventually("the docs thread posts", 120) { self.el("thread-post").exists }
        try await Task.sleep(for: .seconds(1))
        shot("AuditThreadPost")

        let chip = app.buttons.matching(
            NSPredicate(format: "(identifier == 'thread-chip' OR identifier == 'connector') AND label CONTAINS %@", "Update the docs")
        ).firstMatch
        see(chip)
        if wide {
            chip.tap()
            see(el("thread-feed"), 30)
            shot("AuditThreadDone")
        } else {
            try await record("ThreadPush") { chip.tap() }
            see(el("thread-feed"), 30)
            shot("AuditThreadDone")
            try await record("ThreadBack") { self.tap("thread-back") }
            see(el("composer"))

            try await record("OverviewOpen") { self.tap("open-threads") }
            see(el("overview"))
            shot("AuditOverview")
        }

        if wide {
            let refunds = app.buttons.matching(
                NSPredicate(format: "(identifier == 'thread-chip' OR identifier == 'connector') AND label CONTAINS %@", "Prepare refunds")
            ).firstMatch
            if refunds.exists { refunds.tap() } else { threadLink().tap() }
        } else {
            let refunds = all("overview-working").matching(NSPredicate(format: "label CONTAINS %@", "Prepare refunds")).firstMatch
            see(refunds, 30)
            try await record("ThreadZoom") { refunds.tap() }
        }
        see(el("thread-feed"), 30)
        see(el("calls-line"), 60)
        try await eventually("the capsule counts the plan", 30) { self.el("thread-capsule").label.contains("2/5") }
        shot("AuditThread")

        try await record("PlanOpen") { self.tap("thread-capsule") }
        see(el("plan-panel"))
        shot("AuditPlan")
        try await record("PlanClose") { self.tap("plan-close") }
        gone(el("plan-panel"))
        try await record("PlanOpenAgain") { self.tap("thread-capsule") }
        see(el("plan-panel"))
        try await record("PlanCloseOutside") {
            self.app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.75)).tap()
        }
        gone(el("plan-panel"))

        let calls = all("calls-line").element(boundBy: all("calls-line").count - 1)
        try await record("CallsOpen") { self.press(calls) }
        see(el("calls-panel"))
        shot("AuditCalls")
        try await record("CallsClose") { self.tap("calls-close") }
        gone(el("calls-panel"))

        let box = el("composer")
        try await record("ComposerFocus") { box.tap() }
        shot("AuditComposer")
        try await record("ComposerRest") {
            self.app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: 200, dy: 300)).tap()
        }

        if !wide {
            try await record("ZoomBack") { self.tap("thread-back") }
            see(el("overview"))
        }
        _ = pid
    }
}
