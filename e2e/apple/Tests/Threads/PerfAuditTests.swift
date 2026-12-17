import XCTest

/// Scratch, for the performance audit: walks the moves people make most, with a mark before each, so the app's
/// frame log can be cut by move.
final class PerfAuditTests: ShotCase {
    private func stamp() -> Int { Int(Date().timeIntervalSince1970 * 1000) }

    private func move(_ name: String, settle: Double = 2.0, _ go: () -> Void) async throws {
        print("MOVE \(name) \(stamp())")
        go()
        print("DONE \(name) \(stamp())")
        try await Task.sleep(for: .seconds(settle))
    }

    private func worker() throws -> String {
        var long: [[String: Any]] = [
            [
                "mcp": "post_progress",
                "args": [
                    "checklist": [
                        ["text": "Find the double charges", "state": "done"], ["text": "Check the credit notes", "state": "now"],
                        ["text": "Prepare refunds", "state": "todo"], ["text": "Update the export", "state": "todo"],
                        ["text": "Report back", "state": "todo"]
                    ]
                ]
            ]
        ]
        for i in 1...30 {
            long.append(["tool": "Bash", "input": ["command": "echo 'batch \(i)'", "description": "Pull batch \(i) of the charges"]])
            long.append([
                "text":
                    "Batch \(i) is checked. Three customers were charged twice on the 14th, all through the EU account.\n\n- Northwind is owed `$2,140.18`\n- Two others already hold a credit note\n\nThe export now lists the charge, the credit note and the refund on one line."
            ])
        }
        long.append(["tool": "Bash", "input": ["command": "sleep 600; echo done", "description": "Check the October credit notes"]])
        long.append(["text": "never"])
        let rules: [[String: Any]] = [
            ["match": ["start: refunds"], "steps": long],
            [
                "match": ["start: docs"],
                "steps": [
                    ["sleep_ms": 15000], ["mcp": "message_coordinator", "args": ["text": "The refunds page explains the export columns now."]],
                    ["text": "The refunds page explains the export columns now."]
                ]
            ],
            ["match": ["start: receipts"], "steps": [["tool": "Bash", "input": ["command": "echo 41", "description": "Download the receipts"]], ["text": "Done."]]],
            ["match": [""], "steps": [["text": "Okay."]]]
        ]
        let data = try JSONSerialization.data(withJSONObject: ["rules": rules])
        return String(bytes: data, encoding: .utf8) ?? ""
    }

    /// The control: a system search field on a plain list, so the keyboard's own cost on this machine is known.
    private func plainField() async throws {
        let search = app.searchFields.firstMatch
        if !search.exists { app.swipeDown() }
        guard search.waitForExistence(timeout: 10) else { return }
        search.tap()
        skipKeyboardIntro()
        let spot = app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: 200, dy: 420))
        for i in 1...2 {
            let cancel = app.buttons["Cancel"].firstMatch
            let close = app.buttons["Close"].firstMatch
            try await move("SearchBlur\(i)") {
                if cancel.exists { cancel.tap() } else if close.exists { close.tap() } else { spot.tap() }
            }
            try await move("SearchFocus\(i)") { search.tap() }
        }
        let cancel = app.buttons["Cancel"].firstMatch
        let close = app.buttons["Close"].firstMatch
        if cancel.exists { cancel.tap() } else if close.exists { close.tap() } else { spot.tap() }
        try await Task.sleep(for: .seconds(1))
    }

    func testMoves() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        executionTimeAllowance = 850
        let pid = try await broker.project("Billing web")
        try await broker.coordinator(PlanShotsTests.coordinator)
        try await broker.machine("linux-02", scenario: try worker())
        try await launch(appearance: "light")
        try await plainField()
        openChat("Billing web")
        send("start: plan")
        see(text("is rewriting the refunds page"), 60)
        hideKeyboard()
        try await Task.sleep(for: .seconds(2))
        let origin = app.coordinate(withNormalizedOffset: .zero)
        let feedSpot = origin.withOffset(CGVector(dx: 200, dy: 330))
        let box = el("composer")

        for i in 1...2 {
            try await move("LightComposerFocus\(i)") { box.tap() }
            try await move("LightComposerBlur\(i)") { feedSpot.tap() }
        }
        let relay = all("relay-sent").firstMatch
        see(relay)
        for i in 1...2 {
            try await move("RelayOpen\(i)") { relay.tap() }
            try await move("RelayClose\(i)") { relay.tap() }
        }

        for _ in 0..<10 {
            try await broker.chat(pid, "report")
            try await Task.sleep(for: .seconds(1.5))
        }
        try await Task.sleep(for: .seconds(6))
        shot("PerfChat")
        print("PERF:TRACE")
        try await Task.sleep(for: .seconds(4))
        try await move("IdleChat", settle: 5) {}

        for i in 1...3 {
            try await move("ComposerFocus\(i)") { box.tap() }
            try await move("ComposerBlur\(i)") { feedSpot.tap() }
        }
        try await move("ComposerFocus4") { box.tap() }
        try await move("Type", settle: 2.5) { box.typeText("Hello there") }
        try await move("ComposerBlur4") { feedSpot.tap() }
        for i in 1...2 {
            try await move("ChatScrollUp\(i)", settle: 2.5) { self.app.swipeDown(velocity: .fast) }
        }
        for i in 1...2 {
            try await move("ChatScrollDown\(i)", settle: 2.5) { self.app.swipeUp(velocity: .fast) }
        }

        try await move("OverviewOpen") { self.tap("open-threads") }
        see(el("overview"))
        let refunds = all("overview-working").matching(NSPredicate(format: "label CONTAINS %@", "Prepare refunds")).firstMatch
        see(refunds, 30)
        try await move("ThreadZoom", settle: 3) { refunds.tap() }
        see(el("thread-feed"), 30)
        see(el("calls-line"), 60)
        try await Task.sleep(for: .seconds(3))
        shot("PerfThread")
        try await move("IdleThread", settle: 5) {}
        try await move("IdleVariants", settle: 100) {}

        let tbox = el("composer")
        for i in 1...3 {
            try await move("ThreadComposerFocus\(i)") { tbox.tap() }
            try await move("ThreadComposerBlur\(i)") { feedSpot.tap() }
        }
        try await move("ThreadComposerFocus4") { tbox.tap() }
        try await move("ThreadType", settle: 2.5) { tbox.typeText("Hello there") }
        try await move("ThreadComposerBlur4") { feedSpot.tap() }
        for i in 1...3 {
            try await move("PlanOpen\(i)") { self.tap("thread-capsule") }
            if i == 1 { try await move("IdlePlan", settle: 5) {} }
            try await move("PlanClose\(i)") { self.tap("thread-capsule") }
        }
        for i in 1...2 {
            try await move("ThreadScrollUp\(i)", settle: 2.5) { self.app.swipeDown(velocity: .fast) }
        }
        for i in 1...2 {
            try await move("ThreadScrollDown\(i)", settle: 2.5) { self.app.swipeUp(velocity: .fast) }
        }
        let calls = all("calls-line").element(boundBy: all("calls-line").count - 1)
        if calls.exists {
            try await move("CallsOpen") { self.press(calls) }
            if el("calls-close").exists { try await move("CallsClose") { self.tap("calls-close") } }
        }
        try await move("ZoomBack", settle: 3) { self.tap("thread-back") }
        try await Task.sleep(for: .seconds(8))
    }
}
