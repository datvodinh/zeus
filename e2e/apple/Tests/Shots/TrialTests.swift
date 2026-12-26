import XCTest

final class TrialTests: ShotCase {
    private static let quiet = #"""
        {"rules":[
         {"match":["chat.message"],"steps":[{"sleep_ms":1}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private func opens(_ name: String) {
        go("project-row", name)
        comes("chat-feed")
        rest(2.8)
    }

    private func notes(_ name: String, _ count: Int) async throws -> String {
        let chat = try await broker.project(name)
        for i in 1...count {
            let long = i == 28 ? String(repeating: " It also needs the day, the country and the name of whoever asked for it.", count: 6) : ""
            try await broker.chat(chat, "Note \(i): the refund export needs the charge id, the credit note and the amount.\(long)")
        }
        return chat
    }

    /// Threads that fit on the page, only just or not at all, with steps near their end; two that run a step, one of
    /// them after many answers; and one that goes on taking steps.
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
        let slow = (1...20).map { #"{"sleep_ms":2500},"# + step($0) }.joined(separator: ",")
        let runs = #"{"tool":"Bash","input":{"command":"sleep 900","description":"Run every test"}}"#
        return """
            {"rules":[
             {"match":["start: short"],"steps":[\(steps(3)),{"text":"Read all three."}]},
             {"match":["start: middle"],"steps":[\(steps(11)),{"text":"Read all eleven."}]},
             {"match":["start: tall"],"steps":[{"text":"\(long)"},\(steps(7)),{"text":"That is all of it."}]},
             {"match":["start: run"],"steps":[{"text":"I look at the export first."},\(steps(5)),\(runs)]},
             {"match":["start: many"],"steps":[\(talk),{"text":"Now the whole of it."},\(steps(5)),\(runs)]},
             {"match":["start: adds"],"steps":[{"text":"I look at it part by part."},{"sleep_ms":30000},\(slow),\(runs)]}
            ]}
            """
    }

    private func folds(_ what: String, _ id: String = "calls-line") {
        let line = el(id)
        guard line.waitForExistence(timeout: 4), line.isHittable else {
            print("TRIAL \(what): no line to press, frame \(line.exists ? line.frame : .zero)")
            return
        }
        line.tap()
        rest(1.6)
    }

    private func drags(_ by: CGFloat) {
        let from = at(0.5, 0.62)
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: by)), withVelocity: .slow, thenHoldForDuration: 0.3)
        rest(1)
    }

    private func thread(_ title: String, _ walk: () -> Void) {
        go("thread-card", title)
        comes("thread-feed")
        rest(2.2)
        walk()
        leave()
        rest(1.5)
    }

    func test4TheFolds() async throws {
        try XCTSkipIf(wide)
        let p = try await broker.project("Billing web")
        try await broker.machine("linux-02", scenario: Self.worker)
        try await broker.coordinator(Scenarios.coordinator)
        for one in ["short", "middle", "tall", "run", "many", "adds"] { try await broker.chat(p, "start: \(one)") }
        try await launch()
        comes("project-row", "", 30)
        go("project-row", "Billing web")
        for one in ["short", "middle", "tall"] { _ = said("start: \(one) is done.").waitForExistence(timeout: 90) }
        go("open-threads")
        comes("overview")
        rest(2)
        await film("folds") {
            thread("start: adds") {
                rest(1)
                folds("adds opens", "tail")
                rest(12)
                folds("adds closes", "tail")
            }
            thread("start: short") { for turn in ["opens", "closes"] { folds("short \(turn)") } }
            thread("start: run") { for turn in ["opens", "closes"] { folds("run \(turn)", "tail") } }
            thread("start: many") { for turn in ["opens", "closes"] { folds("many \(turn)", "tail") } }
            thread("start: middle") { for turn in ["opens", "closes"] { folds("middle \(turn)") } }
            thread("start: tall") {
                folds("tall opens")
                folds("tall closes")
                folds("tall opens again")
                drags(-420)
                folds("tall closes from its end")
            }
        }
    }

    func test5TheTop() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.quiet)
        _ = try await notes("Five notes", 5)
        _ = try await notes("Twelve notes", 12)
        for (name, look, accent) in [("topDark", "dark", "default"), ("topLight", "light", "default"), ("topMint", "dark", "mint")] {
            try await launch(appearance: look, accent: accent)
            comes("project-row", "", 30)
            rest(2)
            await film(name) {
                for chat in ["Twelve notes", "Five notes", "Twelve notes"] {
                    go("project-row", chat)
                    comes("chat-feed")
                    rest(1.8)
                    leave()
                    rest(1.3)
                }
            }
            app.terminate()
        }
    }

    /// Answers of 9, 26 and 80 lines and several messages at once, in a chat that is laid out whole and in a lazy one.
    private static var answers: String {
        let lines = { (count: Int) -> String in
            (1...count).map { "Line \($0) of the answer: it says what was found." }.joined(separator: "\\n\\n")
        }
        return """
            {"rules":[
             {"match":["nine lines"],"steps":[{"sleep_ms":1500},{"text":"\(lines(6))"},{"sleep_ms":2500}]},
             {"match":["a whole page"],"steps":[{"sleep_ms":1500},{"text":"\(lines(17))"},{"sleep_ms":2500}]},
             {"match":["many pages"],"steps":[{"sleep_ms":1500},{"text":"\(lines(50))"},{"sleep_ms":2500}]},
             {"match":["chat.message"],"steps":[{"sleep_ms":1}]},
             {"match":["New event"],"steps":[{"sleep_ms":1}]}
            ]}
            """
    }

    func test6TheAnswers() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.answers)
        let few = try await notes("Five notes", 5)
        let many = try await notes("Thirty notes", 30)
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        for (board, name, chat) in [("answersFew", "Five notes", few), ("answersMany", "Thirty notes", many)] {
            try await film(board) {
                opens(name)
                for ask in ["nine lines", "a whole page", "many pages"] {
                    try await broker.chat(chat, "Tell me in \(ask).")
                    rest(6.5)
                }
                for one in ["One", "Two", "Three"] { try await broker.chat(chat, "\(one) of three that come at once.") }
                rest(4)
                leave()
                rest(1.3)
            }
        }
    }

    private static let works = #"""
        {"rules":[
         {"match":["to do"],"steps":[{"sleep_ms":4000},{"text":"That is done. The refund export has the charge id, the credit note and the amount now, and I checked it with the refunds of last week."},{"sleep_ms":1500}]},
         {"match":["chat.message"],"steps":[{"sleep_ms":1}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private func deletes(_ words: String) {
        holdWords(words)
        rest(1)
        go("message-delete")
        rest(1.6)
    }

    private func undoes() {
        go("undo-delete", "", 4)
        rest(1.6)
    }

    func test7TheSends() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.works)
        _ = try await notes("Five notes", 5)
        _ = try await notes("Thirty notes", 30)
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        for (board, name) in [("sendsFew", "Five notes"), ("sendsMany", "Thirty notes")] {
            await film(board) {
                opens(name)
                words("composer", "The first one to do")
                rest(1)
                go("send")
                rest(2.2)
                words("composer", "The second one to do is a little longer, so that it takes two or three lines in its bubble")
                rest(0.6)
                go("send")
                rest(14)
                keyboardAway()
                rest(1.5)
                deletes("The first one to do")
                undoes()
                deletes("The second one to do")
                rest(13)
                leave()
                rest(1.3)
            }
        }
    }

    /// A page that stands a little above its end, not at it: a message, an answer, a message of yours, and the arrow.
    func test8ALittleAbove() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.answers)
        let many = try await notes("Thirty notes", 30)
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        try await film("above") {
            opens("Thirty notes")
            drags(46)
            try await broker.chat(many, "Tell me in nine lines.")
            rest(6.5)
            drags(46)
            try await broker.chat(many, "One that comes alone.")
            rest(3)
            drags(46)
            words("composer", "The one I send from there")
            rest(0.6)
            go("send")
            rest(3)
            keyboardAway()
            rest(1)
            drags(320)
            drags(320)
            go("scroll-to-bottom")
            rest(2)
            leave()
            rest(1.3)
        }
    }
}
