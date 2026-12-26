import XCTest

final class TrialTests: ShotCase {
    private var old = false
    override var arguments: [String] { old ? ["-feedOld", "1"] : [] }

    private static let asks = #"""
        {"rules":[
         {"match":["chat.message","which"],"steps":[{"mcp":"request_decision","args":{"question":"Which Stripe account is canonical for refunds?","options":["acct_1Nx","acct_9Qa"],"recommended":0}}]},
         {"match":["decision.answered"],"steps":[{"mcp":"post_message","args":{"text":"Using {{env.text}}."}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private static var worker: String {
        let step = { (i: Int) -> String in
            i % 2 == 1
                ? #"{"tool":"Bash","input":{"command":"echo step \#(i)","description":"Check part \#(i)"}}"#
                : #"{"tool":"Read","input":{"file_path":"README.md"}}"#
        }
        let steps = { (count: Int) -> String in (1...count).map(step).joined(separator: ",") }
        let parts = (1...14).map { "Part \($0) of the summary says what the repository holds, how its pieces fit together and what to run first." }
        let long = parts.joined(separator: "\\n\\n")
        let talk = (1...15).map { #"{"text":"I am done with part \#($0) and go on."},"# + step($0) }.joined(separator: ",")
        let runs = #"{"tool":"Bash","input":{"command":"sleep 900","description":"Run every test"}}"#
        return """
            {"rules":[
             {"match":["start: tall"],"steps":[{"text":"\(long)"},\(steps(7)),{"text":"That is all of it."}]},
             {"match":["start: run"],"steps":[{"text":"I look at the export first."},\(steps(5)),\(runs)]},
             {"match":["start: many"],"steps":[\(talk),{"text":"Now the whole of it."},\(steps(5)),\(runs)]}
            ]}
            """
    }

    private func notes(_ name: String, _ count: Int) async throws -> String {
        let chat = try await broker.project(name)
        for i in 1...count { try await broker.chat(chat, "Note \(i): the refund export needs the charge id, the credit note and the amount.") }
        return chat
    }

    private func folds(_ what: String, _ id: String) {
        let line = el(id)
        guard line.waitForExistence(timeout: 4), line.isHittable else {
            print("TRIAL \(what): no line to press, frame \(line.exists ? line.frame : .zero)")
            return
        }
        line.tap()
        rest(1.6)
    }

    private func thread(_ title: String, _ walk: () -> Void) {
        go("thread-card", title)
        comes("thread-feed")
        rest(2.2)
        walk()
        leave()
        rest(1.5)
    }

    private func threads() async throws {
        let p = try await broker.project("Billing web")
        try await broker.machine("linux-02", scenario: Self.worker)
        try await broker.coordinator(Scenarios.coordinator)
        for one in ["tall", "run", "many"] { try await broker.chat(p, "start: \(one)") }
    }

    private func overview() {
        comes("project-row", "", 30)
        go("project-row", "Billing web")
        _ = said("start: tall is done.").waitForExistence(timeout: 90)
        go("open-threads")
        comes("overview")
        rest(3)
    }

    func test1TheFolds() async throws {
        try XCTSkipIf(wide)
        try await threads()
        try await launch()
        overview()
        await film("foldsMany") { thread("start: many") { for turn in ["opens", "closes", "opens", "closes"] { folds("many \(turn)", "tail") } } }
        await film("foldsRun") { thread("start: run") { for turn in ["opens", "closes"] { folds("run \(turn)", "tail") } } }
        await film("foldsTall") { thread("start: tall") { for turn in ["opens", "closes"] { folds("tall \(turn)", "calls-line") } } }
        app.terminate()
        old = true
        try await launch()
        overview()
        thread("start: many") {
            for turn in ["opens", "closes"] { folds("old, many \(turn)", "tail") }
            print("TRIAL old: folds \(noted("fold")), leapt \(noted("leapt"))")
        }
    }

    private func deletes(_ words: String) {
        holdWords(words)
        rest(1)
        go("message-delete")
        rest(1.6)
    }

    func test2TheAnswers() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.asks)
        let few = try await notes("Five notes", 5)
        let many = try await notes("Thirty notes", 30)
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        for (board, name, chat) in [("askMany", "Thirty notes", many), ("askFew", "Five notes", few)] {
            go("project-row", name)
            comes("chat-feed")
            rest(2)
            try await broker.chat(chat, "Tell me which account is the one for refunds.")
            comes("question-option", "", 30)
            rest(1.5)
            await film(board) {
                go("question-option", "acct_9Qa")
                rest(1.8)
                go("question-undo", "", 4)
                rest(1.8)
                go("question-option", "acct_9Qa")
                rest(15)
                deletes("Tell me which account")
                go("undo-delete", "", 4)
                rest(1.6)
                deletes("Tell me which account")
            }
            leave()
            rest(1.5)
        }
    }
}
