import XCTest

// The scenarios are JSON kept on one line a rule, as in Stack.swift, and the same as apps/pwa/e2e/support/kinds.ts.
// swiftlint:disable line_length

/// Kinds and comments (docs/product/artifacts.md, Kinds and Comments): a thread's deck, chart, diagram, table and
/// media are each drawn by the app from the core's view of its file; a comment sent to the agent wakes the thread,
/// which publishes the change and answers on the slide's pin; the versions open the older one with the way back.
final class ArtifactKindsTests: AppCase {
    func testEachKindAThreadPublishedIsDrawnByTheApp() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        try await seed("start: kinds")
        try await launch()
        openChat("Billing web")
        openAll()

        open("Q4 plan")
        see(el("artifact-deck"))
        for line in ["1 \u{00B7} Q4 plan", "2 \u{00B7} +18%", "3 \u{00B7} Three tiers", "4 \u{00B7} What changes"] { see(text(line)) }
        see(text("$12"))
        let bars = el("chart")
        see(bars)
        XCTAssertTrue(said(bars).contains("Q4 $1.30M"), said(bars))
        tap("thread-back")

        open("Weekly signups")
        see(el("artifact-chart"))
        let lines = el("chart")
        see(lines)
        XCTAssertEqual(lines.label, "Weekly signups")
        XCTAssertTrue(said(lines).contains("W8 Web 214 iPhone 140"), said(lines))
        tap("thread-back")

        open("Refund flow")
        see(el("artifact-diagram"))
        for box in ["Refund asked", "Under 30 days?", "Refund at once", "Support reviews it"] { see(text(box)) }
        tap("thread-back")

        open("Regions")
        see(el("artifact-table"))
        let table = el("table")
        see(table)
        for cell in ["Region", "Revenue", "North", "West"] { see(table.staticTexts[cell]) }
        tap("thread-back")

        open("Launch shots")
        see(el("artifact-media"))
        let hero = el("media-item")
        see(hero)
        XCTAssertEqual(hero.label, "The new pricing page")
    }

    func testACommentSentToTheAgentComesBackToItsPin() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        try await seed("start: deck")
        try await launch()
        openChat("Billing web")
        openAll()
        open("Q4 plan")
        see(el("artifact-deck"))

        tap("artifact-comment")
        see(el("artifact-picking"))
        XCTAssertEqual(el("artifact-pick-hint").label, "Tap a slide to comment")
        pick("Slide 2 \u{00B7} +18%")
        see(el("artifact-composer"))
        XCTAssertEqual(el("comment-anchor").label, "Slide 2 \u{00B7} +18%")
        type("comment-text", "Measure it against Q3")
        el("comment-send-agent").tap()
        gone(el("artifact-composer"))

        let pin = el("comment-pin")
        see(pin)
        try await eventually("the thread answers the comment", 120) { pin.label == "1 comment, answered" }
        see(el("artifact-updated"))
        XCTAssertEqual(el("artifact-comment").value as? String, "1 comment")
        pin.tap()
        see(el("artifact-comments"))
        let answer = el("comment-answer")
        see(answer)
        XCTAssertTrue(answer.label.contains("Revenue is measured against Q3 now.") && answer.label.contains("Addressed in v2"), answer.label)
        tap("comment-show-live")
        gone(el("artifact-comments"))
        XCTAssertEqual(el("artifact-version").label, "v2")
        see(text("against $1.17M in Q3"))

        tap("artifact-versions-open")
        see(el("artifact-versions"))
        let rows = all("artifact-version-row")
        try await eventually("both versions are listed") { rows.count == 2 }
        XCTAssertTrue(rows.element(boundBy: 0).label.contains("Measured against Q3"), rows.element(boundBy: 0).label)
        rows.element(boundBy: 1).tap()
        let back = el("artifact-looking-back")
        see(back)
        XCTAssertTrue(back.label.contains("Viewing v1 of 2"), back.label)
        see(text("against $1.10M in Q2"))
        // The sheet of versions still slides away over the bar, and a touch made meanwhile is lost.
        gone(el("artifact-versions"))
        back.tap()
        gone(back)
        XCTAssertEqual(el("artifact-version").label, "v2")

        tap("artifact-thread")
        see(text("On Q4 plan \u{00B7} Slide 2 \u{00B7} +18%: Measure it against Q3"), 60)
    }

    /// The desk: the title opens the versions. Its name puts it first of this class's desk tests, so it is the one that
    /// takes the iPad simulator's slow first launch.
    func testOnTheDeskATitleOpensTheVersions() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        try await seed("start: deck")
        try await launch()
        openChat("Billing web")
        openAll()
        open("Q4 plan")
        see(el("artifact-deck"))

        let cap = el("artifact-cap")
        XCTAssertTrue(cap.label.contains("v1"), cap.label)
        cap.tap()
        see(el("artifact-versions"))
        see(all("artifact-version-row").firstMatch)
    }

    /// The desk: the composer and then the slide's comments with the agent's answer open under the slide.
    func testOnTheDeskTheCommentsOpenUnderTheirSlide() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        try await seed("start: deck")
        try await launch()
        openChat("Billing web")
        openAll()
        open("Q4 plan")
        see(el("artifact-deck"))

        tap("artifact-comment")
        see(el("artifact-picking"))
        pick("Slide 2 \u{00B7} +18%")
        see(el("comment-anchor"))
        XCTAssertFalse(el("artifact-composer").exists, "on the desk the composer opens under the slide")
        type("comment-text", "Measure it against Q3")
        hideKeyboard()
        el("comment-send-agent").tap()
        see(el("comment"))
        let answer = el("comment-answer")
        see(answer, 120)
        XCTAssertTrue(answer.label.contains("Revenue is measured against Q3 now."), answer.label)
        el("comment-show-live").tap()
        let cap = el("artifact-cap")
        try await eventually("v2 is shown") { cap.label.contains("v2") }
        see(text("against $1.17M in Q3"))
    }

    /// Billing web, whose thread for `start` has published and ended its turn.
    private func seed(_ start: String) async throws {
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactKindScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactKindScenarios.worker)
        try await broker.chat(p, start)
        _ = try await ArtifactScenarios.ended(broker, p, start, test: self)
    }

    /// See all: from the chat on the iPhone, in the pane on the desk.
    private func openAll() {
        if wide {
            if !el("overview").exists { tap("open-threads") }
            see(el("overview"))
        } else {
            openOverview()
        }
        tap("artifacts-all")
        see(el("artifacts-screen"))
    }

    private func open(_ title: String) {
        let p = all("artifact-preview").matching(NSPredicate(format: "label BEGINSWITH %@", "Open \(title)")).firstMatch
        see(p)
        p.tap()
        see(el("artifact-viewer"))
    }

    /// Comment mode's target over a part, by the part's name.
    private func pick(_ part: String) {
        let p = all("artifact-pick").matching(NSPredicate(format: "label == %@", "Comment on \(part)")).firstMatch
        see(p)
        p.tap()
    }

    /// What a chart says to VoiceOver after its title: each label with its values as shown.
    private func said(_ e: XCUIElement) -> String { e.value as? String ?? "" }

    /// The iPad's keyboard covers the composer's buttons under a slide low on the screen.
    private func hideKeyboard() {
        #if os(iOS)
            let hide = app.keyboards.buttons["Hide keyboard"].firstMatch
            if hide.exists { hide.tap() }
        #endif
    }
}

@MainActor
enum ArtifactKindScenarios {
    /// Starts a thread for "start: …".
    static let coordinator = #"""
        {"rules":[
         {"match":["chat.message","start: "],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    /// "start: kinds" publishes a deck, a chart, a diagram, a table and media; "start: deck" the deck alone. Woken by a
    /// comment, the thread publishes the deck's next version and answers the comment.
    static let worker = #"""
        {"rules":[
         {"match":["commented on your artifact"],"capture":{"comment":"\\(comment ([^)]+)\\)"},"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/q4 && printf '%s\\n' '{\"slides\":[{\"id\":\"cover\",\"eyebrow\":\"Billing web\",\"title\":\"Q4 plan\",\"subtitle\":\"Pricing and revenue for the quarter\"},{\"id\":\"revenue\",\"eyebrow\":\"Revenue, Q4\",\"title\":\"+18%\",\"text\":\"$1.30M against $1.17M in Q3\",\"chart\":{\"type\":\"bar\",\"labels\":[\"Q2\",\"Q3\",\"Q4\"],\"series\":[{\"values\":[1.1,1.17,1.3]}],\"prefix\":\"$\",\"suffix\":\"M\"}},{\"id\":\"tiers\",\"title\":\"Three tiers\",\"columns\":[{\"title\":\"Starter\",\"value\":\"$0\",\"text\":\"For one person\"},{\"title\":\"Team\",\"value\":\"$12\",\"text\":\"A seat a month\"},{\"title\":\"Business\",\"value\":\"$29\",\"text\":\"With SSO and audit\"}]},{\"id\":\"next\",\"title\":\"What changes\",\"points\":[\"Annual plans get two months free\",\"Seats bill by the day\"]}]}' > artifacts/q4/deck.json","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/q4","kind":"deck","artifact":"q4","base":1,"note":"Measured against Q3"}},{"mcp":"artifact_reply","args":{"comment":"{{var.comment}}","text":"Revenue is measured against Q3 now."}},{"text":"Answered the comment."}]},
         {"match":["start: deck"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/q4 && printf '%s\\n' '{\"slides\":[{\"id\":\"cover\",\"eyebrow\":\"Billing web\",\"title\":\"Q4 plan\",\"subtitle\":\"Pricing and revenue for the quarter\"},{\"id\":\"revenue\",\"eyebrow\":\"Revenue, Q4\",\"title\":\"+18%\",\"text\":\"$1.30M against $1.10M in Q2\",\"chart\":{\"type\":\"bar\",\"labels\":[\"Q2\",\"Q3\",\"Q4\"],\"series\":[{\"values\":[1.1,1.17,1.3]}],\"prefix\":\"$\",\"suffix\":\"M\"}},{\"id\":\"tiers\",\"title\":\"Three tiers\",\"columns\":[{\"title\":\"Starter\",\"value\":\"$0\",\"text\":\"For one person\"},{\"title\":\"Team\",\"value\":\"$12\",\"text\":\"A seat a month\"},{\"title\":\"Business\",\"value\":\"$29\",\"text\":\"With SSO and audit\"}]},{\"id\":\"next\",\"title\":\"What changes\",\"points\":[\"Annual plans get two months free\",\"Seats bill by the day\"]}]}' > artifacts/q4/deck.json","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/q4","kind":"deck","title":"Q4 plan"}},{"text":"Done."}]},
         {"match":["start: kinds"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/q4 && printf '%s\\n' '{\"slides\":[{\"id\":\"cover\",\"eyebrow\":\"Billing web\",\"title\":\"Q4 plan\",\"subtitle\":\"Pricing and revenue for the quarter\"},{\"id\":\"revenue\",\"eyebrow\":\"Revenue, Q4\",\"title\":\"+18%\",\"text\":\"$1.30M against $1.10M in Q2\",\"chart\":{\"type\":\"bar\",\"labels\":[\"Q2\",\"Q3\",\"Q4\"],\"series\":[{\"values\":[1.1,1.17,1.3]}],\"prefix\":\"$\",\"suffix\":\"M\"}},{\"id\":\"tiers\",\"title\":\"Three tiers\",\"columns\":[{\"title\":\"Starter\",\"value\":\"$0\",\"text\":\"For one person\"},{\"title\":\"Team\",\"value\":\"$12\",\"text\":\"A seat a month\"},{\"title\":\"Business\",\"value\":\"$29\",\"text\":\"With SSO and audit\"}]},{\"id\":\"next\",\"title\":\"What changes\",\"points\":[\"Annual plans get two months free\",\"Seats bill by the day\"]}]}' > artifacts/q4/deck.json","description":"Draft"}},{"tool":"Bash","input":{"command":"mkdir -p artifacts/revenue artifacts/refunds artifacts/regions artifacts/shots && printf '%s\\n' '{\"type\":\"line\",\"title\":\"Weekly signups\",\"caption\":\"The last eight weeks\",\"labels\":[\"W1\",\"W2\",\"W3\",\"W4\",\"W5\",\"W6\",\"W7\",\"W8\"],\"series\":[{\"name\":\"Web\",\"values\":[120,135,150,149,170,182,190,214]},{\"name\":\"iPhone\",\"values\":[80,84,90,101,99,120,131,140]}]}' > artifacts/revenue/chart.json && printf '%s\\n' '{\"title\":\"Refund flow\",\"nodes\":[{\"id\":\"ask\",\"label\":\"Refund asked\",\"shape\":\"round\"},{\"id\":\"days\",\"label\":\"Under 30 days?\",\"shape\":\"diamond\"},{\"id\":\"auto\",\"label\":\"Refund at once\"},{\"id\":\"review\",\"label\":\"Support reviews it\"}],\"edges\":[{\"from\":\"ask\",\"to\":\"days\"},{\"from\":\"days\",\"to\":\"auto\",\"label\":\"yes\"},{\"from\":\"days\",\"to\":\"review\",\"label\":\"no\"}]}' > artifacts/refunds/diagram.json && printf '%s\\n' 'Region,Customers,Revenue\nNorth,1204,412000\nSouth,980,356500\nEast,1530,498200\nWest,760,251900' > artifacts/regions/table.csv && printf '%s\\n' '{\"title\":\"Launch shots\",\"items\":[{\"id\":\"hero\",\"file\":\"hero.png\",\"caption\":\"The new pricing page\"}]}' > artifacts/shots/media.json && printf '%s' 'iVBORw0KGgoAAAANSUhEUgAAAKAAAABaCAIAAACwpMoFAAAAzklEQVR42u3RsQkAIAwAQccQXMXO/ccJtq4gNgFz8BP8td6HPq5ZAFiABViABViABRiwAAuwAAuwAAswYAEWYAEWYAEWYAEGLMBvRexSAQYMGDBgwIABAwYMGDBgwIABAwYMGDBgwIABAwYMGDBgwIABAwYMuAbwnCulasBZnwEDBgwYMGDAgAEDBgwYMGDAgAEDBgwYMGDAgAEDBgwYMGDAgAEDBlwDWIAFWIABuwBYgAVYgAVYgAUYsAALsAALsAALMGABFmABFmAB1k0HF9JjJ0LSqNsAAAAASUVORK5CYII=' | base64 -d > artifacts/shots/hero.png","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/q4","kind":"deck","title":"Q4 plan"}},{"mcp":"artifact_publish","args":{"path":"artifacts/revenue","kind":"chart","title":"Weekly signups"}},{"mcp":"artifact_publish","args":{"path":"artifacts/refunds","kind":"diagram","title":"Refund flow"}},{"mcp":"artifact_publish","args":{"path":"artifacts/regions","kind":"table","title":"Regions"}},{"mcp":"artifact_publish","args":{"path":"artifacts/shots","kind":"media","title":"Launch shots"}},{"text":"Published the kinds."}]}
        ]}
        """#
}

// swiftlint:enable line_length
