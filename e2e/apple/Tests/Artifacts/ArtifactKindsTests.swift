import XCTest

// The scenarios are JSON kept on one line a rule, as in Stack.swift, and the same as apps/pwa/e2e/support/kinds.ts.
// swiftlint:disable line_length

/// Kinds and comments (docs/product/artifacts.md, Kinds and Comments): a thread's deck, chart, diagram, table and
/// media are each drawn by the app from the core's view of its file; a comment on a slide wakes the thread, which
/// publishes the change and answers on the slide's pin; the title opens the versions, and an older one has the way back.
final class ArtifactKindsTests: AppCase {
    func testEachKindAThreadPublishedIsDrawnByTheApp() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        try await files("start: kinds")

        open("Q4 plan")
        see(el("artifact-deck"))
        see(said("1. Q4 plan"))
        see(said("2. +18%"))
        let bars = el("chart")
        see(bars)
        XCTAssertTrue(values(bars).contains("Q4 $1.30M"), values(bars))
        app.swipeUp()
        see(said("4. What changes"))
        see(text("$12"))
        leave()

        open("Weekly signups")
        see(el("artifact-chart"))
        let lines = el("chart")
        see(lines)
        XCTAssertEqual(lines.label, "Weekly signups")
        XCTAssertTrue(values(lines).contains("W8 Web 214 iPhone 140"), values(lines))
        leave()

        open("Refund flow")
        see(el("artifact-diagram"))
        for box in ["Refund asked", "Under 30 days?", "Refund at once", "Support reviews it"] { see(text(box)) }
        leave()

        open("Regions")
        see(el("artifact-table"))
        for cell in ["Region", "Revenue", "North", "West"] { see(el("table").staticTexts[cell]) }
        leave()

        open("Launch shots")
        see(el("artifact-media"))
        see(el("media-item"))
        XCTAssertEqual(el("media-item").label, "The new pricing page")
    }

    func testACommentSentToTheAgentComesBackToItsPin() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        try await files("start: deck")
        open("Q4 plan")
        comment(on: "2. +18%", "Measure it against Q3")
        see(said("Revenue is measured against Q3 now."), 120)
        see(said("Changed in v2"))
        tap("comment-show-live")
        gone(el("comments"))
        see(text("against $1.17M in Q3"))
        XCTAssertEqual(el("comment-pin").label, "1 comment, answered")
        XCTAssertEqual(el("artifact-comments").label, "1 comment")

        try await version("v2")
        tap("artifact-cap")
        let rows = all("artifact-version-row")
        try await eventually("both versions are listed") { rows.count == 2 }
        XCTAssertTrue(rows.element(boundBy: 0).label.contains("Measured against Q3"), rows.element(boundBy: 0).label)
        rows.element(boundBy: 1).tap()
        let back = el("artifact-looking-back")
        see(back)
        XCTAssertTrue(back.label.contains("Viewing v1 of 2"), back.label)
        see(text("against $1.10M in Q2"))
        back.tap()
        gone(back)
        try await version("v2")

        tap("artifact-more")
        tap("artifact-thread")
        see(said("Measure it against Q3"), 60)
    }

    /// The desk: the title opens the versions; a slide's comments, the agent's answer too, stand at the slide.
    func testOnTheDeskTheVersionsAndASlidesComments() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        landscape()
        try await files("start: deck")
        open("Q4 plan")
        try await version("v1")
        tap("artifact-cap")
        see(el("artifact-version-row"))
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.4, dy: 0.4)).tap()
        gone(el("artifact-version-row"))

        comment(on: "2. +18%", "Measure it against Q3")
        see(said("Revenue is measured against Q3 now."), 120)
        tap("comment-show-live")
        try await version("v2")
        see(text("against $1.17M in Q3"))
    }

    /// Billing web's files, whose thread for `start` has published and ended its turn.
    private func files(_ start: String) async throws {
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactKindScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactKindScenarios.worker)
        try await broker.chat(p, start)
        _ = try await ArtifactScenarios.ended(broker, p, start, test: self)
        try await launch()
        openChat("Billing web")
        openOverview("files")
    }

    private func open(_ title: String) {
        let made = all("artifact-open").matching(NSPredicate(format: "label BEGINSWITH %@", "Open \(title)")).firstMatch
        guard see(made) else { return }
        made.tap()
        see(el("artifact-viewer"))
    }

    /// Holds a slide by the words under it, and writes a comment to the agent.
    private func comment(on slide: String, _ words: String) {
        let caption = said(slide)
        guard see(caption) else { return }
        caption.press(forDuration: 0.9)
        tap("hold-comment")
        see(el("comments"))
        see(said("Slide 2 \u{00B7} +18%"))
        type("comment-text", words)
        tap("send")
        see(el("comment"))
        XCTAssertTrue(text(words).exists)
    }

    private func version(_ v: String) async throws {
        try await eventually("the title says \(v); it says \(el("artifact-cap").label)") { el("artifact-cap").label.contains(", \(v),") }
    }

    /// What a chart says to VoiceOver after its title: each label with its values as shown.
    private func values(_ e: XCUIElement) -> String { e.value as? String ?? "" }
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
