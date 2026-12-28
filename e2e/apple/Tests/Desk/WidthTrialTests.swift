import XCTest

// swiftlint:disable line_length

/// Pictures of what goes under the bars, in the chat and in the pane. With `-blurScale 0` the blur keeps the system's own
/// scale, with another number it takes that one.
final class WidthTrialTests: AppCase {
    private var scale = ""
    override var arguments: [String] { scale.isEmpty ? [] : ["-blurScale", scale] }

    func test1Pictures() async throws {
        try XCTSkipUnless(wide)
        landscape()
        let project = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await broker.chat(project, "start: fix Safari checkout")
        try await Task.sleep(for: .seconds(12))
        for words in ["seed files", "How is it going?", "Which account?", "And the rest?"] {
            try await broker.chat(project, words)
            try await Task.sleep(for: .seconds(5))
        }
        try await launch(appearance: "dark")
        openChat("Billing web")
        see(said("Two of the three"), 60)
        try await Task.sleep(for: .seconds(3))
        walk("own", 8)
        openPane()
        try await Task.sleep(for: .seconds(3))
        pane("own", 6)

        for (name, value) in [("system", "0"), ("double", "2")] {
            app.terminate()
            scale = value
            try await launch(keepCache: true, appearance: "dark")
            openChat("Billing web")
            see(said("Two of the three"), 60)
            try await Task.sleep(for: .seconds(3))
            walk(name, 4)
        }

        app.terminate()
        scale = ""
        try await launch(keepCache: true, appearance: "light")
        openChat("Billing web")
        see(said("Two of the three"), 60)
        try await Task.sleep(for: .seconds(3))
        walk("light", 4)
        openPane()
        try await Task.sleep(for: .seconds(3))
        pane("light", 3)
    }

    private func openPane() {
        if !el("pane").waitForExistence(timeout: 2) { tap("open-threads") }
        if el("thread-feed").waitForExistence(timeout: 2) { return }
        let row = threadRow("Fix Safari checkout")
        if see(row) { row.tap() }
        see(el("thread-feed"))
    }

    private func walk(_ name: String, _ steps: Int) {
        if el("pane").waitForExistence(timeout: 2) {
            tap("open-threads")
            gone(el("pane"))
        }
        for step in 0..<steps {
            picture("\(name)-chat\(step)")
            pull(0.4)
        }
    }

    private func pane(_ name: String, _ steps: Int) {
        for step in 0..<steps {
            picture("\(name)-pane\(step)")
            pull(0.85)
        }
    }

    private func pull(_ x: CGFloat) {
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: x, dy: 0.4))
        from.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: x, dy: 0.47)), withVelocity: .slow, thenHoldForDuration: 0.3)
    }

    private func picture(_ name: String) {
        Thread.sleep(forTimeInterval: 1.5)
        let shot = XCTAttachment(data: XCUIScreen.main.screenshot().pngRepresentation, uniformTypeIdentifier: "public.png")
        shot.name = name
        shot.lifetime = .keepAlways
        add(shot)
    }

    private static let long =
        "Two of the three October invoices are refunded in the currency of the invoice. The third is held by the bank until Monday, so the refund thread stays open and I will check it again then.\\n\\nWhat changed:\\n\\n- **Rates** come from `rates.json`, one file for all regions\\n- Rounding happens once, at the end\\n- The old export stays until the new one matches it line for line\\n\\n```ts\\nconst total = lines.reduce((sum, l) => sum + l.amount * l.rate, 0);\\nreturn round(total, invoice.currency);\\n```\\n\\nThat is all for today."

    private static let coordinator = """
        {"rules":[
         {"match":["chat.message","start:"],"steps":[{"mcp":"post_message","args":{"text":"On it."}},{"mcp":"start_thread","args":{"title":"Fix Safari checkout","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
         {"match":["chat.message","seed files"],"steps":[
           {"mcp":"files_write","args":{"path":"outputs/plan.md","text":"# Plan"}},
           {"mcp":"files_write","args":{"path":"outputs/refunds.csv","text":"customer,amount"}},
           {"mcp":"post_message","args":{"text":"Done. Both are in Outputs.","files":["outputs/plan.md","outputs/refunds.csv"]}}]},
         {"match":["chat.message","How is it"],"steps":[{"mcp":"post_message","args":{"text":"\(long)"}}]},
         {"match":["chat.message"],"steps":[{"mcp":"post_message","args":{"text":"\(long)"}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """

    private static let worker = """
        {"rules":[
         {"match":["start:"],"steps":[
           {"text":"\(long)"},
           {"tool":"Bash","input":{"command":"echo '40 passed'","description":"Run the checkout tests"}},
           {"text":"\(long)"}]},
         {"match":[""],"steps":[{"text":"Okay."}]}
        ]}
        """
}

// swiftlint:enable line_length
