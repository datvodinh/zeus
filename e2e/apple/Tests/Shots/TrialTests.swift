import XCTest

final class TrialTests: ShotCase {
    private var rides = false
    override var arguments: [String] { rides ? ["-feedAsk", "1"] : [] }

    private static let asks = #"""
        {"rules":[
         {"match":["chat.message","which"],"steps":[{"mcp":"request_decision","args":{"question":"Which Stripe account is canonical for refunds?","options":["acct_1Nx","acct_9Qa"],"recommended":0}}]},
         {"match":["chat.message","start:"],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
         {"match":["decision.answered"],"steps":[{"mcp":"post_message","args":{"text":"Using {{env.text}}."}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private static var asker: String {
        let parts = { (count: Int) -> String in
            (1...count).map { #"{"text":"Part \#($0): one of the two accounts holds refunds from before October, the other one those after it."}"# }.joined(separator: ",")
        }
        let read = #"{"tool":"Read","input":{"file_path":"README.md"}},{"tool":"Bash","input":{"command":"sleep 30","description":"Compare both accounts"}}"#
        let ask = #"{"mcp":"ask_user","args":{"questions":[{"question":"Which Stripe account is canonical for refunds?","options":["acct_1Nx","acct_9Qa"]}]}}"#
        let rule = { (name: String, count: Int) -> String in
            #"{"match":["start: \#(name)"],"steps":[\#(parts(count)),\#(read),\#(ask),{"text":"Refunds go through that account now."}]}"#
        }
        return #"{"rules":[\#(rule("long", 9)),\#(rule("short", 1))]}"#
    }

    private func notes(_ name: String, _ count: Int) async throws -> String {
        let chat = try await broker.project(name)
        for i in 1...count { try await broker.chat(chat, "Note \(i): the refund export needs the charge id, the credit note and the amount.") }
        return chat
    }

    private func answers() {
        rest(1.5)
        go("question-option", "acct_9Qa")
        rest(1.8)
        go("question-undo", "", 4)
        rest(1.8)
        go("question-option", "acct_9Qa")
        rest(2.5)
    }

    func test1ItAsksInTheChat() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.asks)
        let few = try await notes("Five notes", 5)
        let many = try await notes("Thirty notes", 30)
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        for (board, name, chat) in [("comesMany", "Thirty notes", many), ("comesFew", "Five notes", few)] {
            go("project-row", name)
            comes("chat-feed")
            rest(2)
            await film(board) {
                try? await broker.chat(chat, "Tell me which account is the one for refunds.")
                comes("question-option", "", 30)
                answers()
            }
            leave()
            rest(1.5)
        }
    }

    func test2AThreadAsks() async throws {
        try XCTSkipIf(wide)
        let p = try await broker.project("Billing web")
        try await broker.machine("linux-02", scenario: Self.asker)
        try await broker.coordinator(Self.asks)
        for way in ["page", "feed"] {
            rides = way == "feed"
            try await launch()
            comes("project-row", "", 30)
            go("project-row", "Billing web")
            comes("chat-feed")
            for name in ["long", "short"] {
                let title = "start: \(name) \(way)"
                try await broker.chat(p, title)
                let at = Date()
                go("open-threads")
                comes("overview")
                go("thread-card", title, 20)
                comes("tail", "", 20)
                rest(max(0, 24 - Date().timeIntervalSince(at)))
                await film("\(name)\(way)") {
                    comes("question-option", "", 30)
                    answers()
                }
                leave()
                rest(1.5)
                leave()
                rest(1.5)
            }
            app.terminate()
        }
    }
}
