import XCTest

final class TrialTests: ShotCase {
    private var read = ""
    private var extra: [String] = []
    override var arguments: [String] { extra }

    private static let asks = #"""
        {"rules":[
         {"match":["chat.message","which"],"steps":[{"mcp":"request_decision","args":{"question":"Which Stripe account is canonical for refunds?","options":["acct_1Nx · US","acct_9Qa · EU"],"recommended":0}}]},
         {"match":["work"],"steps":[{"sleep_ms":20000}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private func opens(_ name: String) {
        go("project-row", name)
        comes("chat-feed")
        rest(2.8)
        tells("\(name) opens")
    }

    private func tells(_ what: String) {
        let entries = el("chrome-log").label.split(separator: ";").map(String.init)
        let from = entries.lastIndex(of: read).map { $0 + 1 } ?? 0
        for entry in entries[from...] { print("TRIAL \(what) | \(entry)") }
        read = entries.last ?? read
    }

    private func keys(_ name: String) {
        go("composer")
        skipKeyboardIntro()
        rest(2)
        tells("\(name) up")
        keyboardAway()
        rest(2)
        tells("\(name) down")
    }

    private func pulls(_ name: String) {
        go("composer")
        rest(2)
        tells("\(name) up again")
        at(0.5, 0.25).press(forDuration: 0.05, thenDragTo: at(0.5, 0.36))
        rest(2)
        tells("\(name) pulled")
    }

    /// A message of three lines, sent and answered while the keyboard is up.
    private func writes(_ name: String) {
        go("composer")
        rest(1.5)
        app.typeText("This one is longer, so that the box has to grow to a third line while I am typing it, and then it leaves.")
        rest(1)
        tells("\(name) typed")
        go("send")
        rest(3)
        tells("\(name) sent")
        keyboardAway()
        rest(2)
        tells("\(name) down again")
    }

    private func lands(_ words: String) {
        let line = said(words)
        let there = line.exists
        print("TRIAL lands exists=\(there) hittable=\(there && line.isHittable) frame=\(there ? line.frame : .zero) box=\(el("composer").frame) arrow=\(el("scroll-to-bottom").exists)")
    }

    private func farUp(_ swipes: Int) {
        for _ in 0..<swipes { app.swipeDown(velocity: .fast) }
        rest(1)
        tells("far up")
    }

    private func arrow(_ words: String) {
        go("scroll-to-bottom")
        rest(2.8)
        tells("arrow")
        lands(words)
    }

    func test1TheKeyboard() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.asks)
        for (name, count) in [("One note", 1), ("Five notes", 5), ("Twelve notes", 12)] {
            let p = try await broker.project(name)
            for i in 1...count { try await broker.chat(p, "Note \(i): the refund export needs the charge id, the credit note and the amount.") }
        }
        let asked = try await broker.project("A question")
        try await broker.chat(asked, "The refunds are due on Friday.")
        try await broker.chat(asked, "which account do we use?")
        _ = try await broker.project("Fresh one")
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        await film("keyboard") {
            for name in ["One note", "Five notes", "Twelve notes"] {
                opens(name)
                keys(name)
                pulls(name)
                if name == "Five notes" { writes(name) }
                leave()
                rest(1.2)
            }
            opens("A question")
            for turn in ["folds", "opens"] {
                go("question-fold", "", 5)
                rest(2)
                tells("A question \(turn)")
            }
            leave()
            rest(1.2)
            opens("Fresh one")
            go("composer")
            rest(1.5)
            app.typeText("Hello there")
            go("send")
            rest(2)
            tells("the first message")
            keyboardAway()
            rest(2)
            tells("the first message down")
            pulls("the first message")
        }
    }

    func test2TheArrow() async throws {
        try XCTSkipIf(wide)
        let p = try await broker.project("Mobile app")
        try await broker.coordinator(Self.asks)
        try await uneven(p, "Mobile app", 80)
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        try await film("arrow") {
            opens("Mobile app")
            for _ in 0..<3 {
                up()
                rest(0.3)
            }
            try await broker.chat(p, "One more while you read.")
            rest(1.5)
            farUp(8)
            arrow("One more while you read.")
            farUp(8)
            arrow("One more while you read.")
            keys("Mobile app")
            lands("One more while you read.")
            try await broker.chat(p, "Now work for a while.")
            rest(2)
            tells("at work")
            lands("Now work for a while.")
            farUp(8)
            arrow("Now work for a while.")
            up()
            rest(1)
            arrow("Now work for a while.")
            farUp(3)
            rest(16)
            print("TRIAL the work is over, the arrow says \(el("scroll-to-bottom").label)")
            try await broker.chat(p, "And one last word.")
            rest(1.5)
            print("TRIAL a message came, the arrow says \(el("scroll-to-bottom").label)")
            arrow("And one last word.")
            edgeBack()
            opens("Mobile app")
        }
    }

    /// The model's sheet over the keyboard, with another agent from its menu; a thread's Details over the keyboard; and
    /// a new thread's page.
    func test3TheModel() async throws {
        try XCTSkipIf(wide)
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", harnesses: ["claude-code", "computer-use", "codex"])
        for i in 1...6 { try await broker.chat(p, "Note \(i): the refund export needs the charge id, the credit note and the amount.") }
        try await broker.chat(p, "start: fix the button")
        try await launch()
        comes("project-row", "", 30)
        rest(2)
        await film("model") {
            opens("Billing web")
            words("composer", "Two words")
            rest(1)
            otherModel()
            app.typeText(" and two more")
            rest(1.5)
            go("model-capsule")
            comes("model-row", "", 60)
            rest(1.5)
            swipesAway("model-popover")
            keyboardAway()
            rest(1.5)
            openThread(threadLink())
            rest(3)
            words("composer", "In the thread")
            rest(1)
            go("thread-more")
            rest(1)
            go("toggle-details")
            rest(2.5)
            pick("inbound", "Ask")
            rest(2.5)
            print("TRIAL over the details keyboard=\(keyboardUp)")
            go("sheet-close")
            rest(2.5)
            print("TRIAL details closed keyboard=\(keyboardUp)")
            leave()
            rest(1.5)
            openOverview()
            rest(1.5)
            go("new-thread")
            comes("new-thread-page")
            rest(2.5)
            otherModel()
            app.typeText("Check the refunds")
            rest(1.5)
            leave()
            rest(1.5)
        }
    }

    /// Threads that fit on the page, only just or not at all, with steps near their end; one that runs a step.
    private static var worker: String {
        let steps = { (count: Int) in
            (1...count).map { i in
                i % 2 == 1
                    ? #"{"tool":"Bash","input":{"command":"echo step \#(i)","description":"Check part \#(i)"}}"#
                    : #"{"tool":"Read","input":{"file_path":"README.md"}}"#
            }
            .joined(separator: ",")
        }
        let parts = (1...14).map { "Part \($0) of the summary says what the repository holds, how its pieces fit together and what to run first." }
        let long = parts.joined(separator: "\\n\\n")
        return """
            {"rules":[
             {"match":["start: short"],"steps":[\(steps(3)),{"text":"Read all three."}]},
             {"match":["start: middle"],"steps":[\(steps(11)),{"text":"Read all eleven."}]},
             {"match":["start: tall"],"steps":[{"text":"\(long)"},\(steps(7)),{"text":"That is all of it."}]},
             {"match":["start: run"],"steps":[{"text":"I look at the export first."},\(steps(5)),
              {"tool":"Bash","input":{"command":"sleep 900","description":"Run every test"}}]}
            ]}
            """
    }

    private func folds(_ what: String) {
        let line = el("calls-line")
        guard line.waitForExistence(timeout: 4), line.isHittable else {
            print("TRIAL \(what): no line to press, frame \(line.exists ? line.frame : .zero)")
            return
        }
        line.tap()
        rest(1.6)
        tells(what)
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
        tells("\(title) opens")
        walk()
        leave()
        rest(1.5)
    }

    private func deletes(_ words: String) {
        holdWords(words)
        rest(1)
        go("message-delete")
        rest(2)
        tells("deleted \(words)")
    }

    private func undoes(_ words: String) {
        go("undo-delete", "", 4)
        rest(2)
        tells("back again \(words)")
    }

    private func longThreads(_ what: String) {
        thread("start: middle") {
            folds("\(what) middle opens")
            folds("\(what) middle closes")
            folds("\(what) middle opens again")
            drags(-240)
            folds("\(what) middle closes from its end")
        }
        thread("start: tall") {
            folds("\(what) tall opens")
            folds("\(what) tall closes")
            folds("\(what) tall opens again")
            drags(-420)
            folds("\(what) tall closes from its end")
            folds("\(what) tall opens once more")
            drags(-150)
            folds("\(what) tall closes from halfway")
        }
    }

    func test4TheFolds() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.asks)
        let p = try await broker.project("Billing web")
        try await broker.machine("linux-02", scenario: Self.worker)
        for (name, count) in [("Five notes", 5), ("Thirty notes", 30)] {
            let chat = try await broker.project(name)
            for i in 1...count {
                let long = i == 28 ? String(repeating: " It also needs the day, the country and the name of whoever asked for it.", count: 6) : ""
                try await broker.chat(chat, "Note \(i): the refund export needs the charge id, the credit note and the amount.\(long)")
            }
        }
        try await Task.sleep(for: .seconds(3))
        try await broker.coordinator(Scenarios.coordinator)
        for one in ["short", "middle", "tall", "run"] { try await broker.chat(p, "start: \(one)") }
        try await launch()
        comes("project-row", "", 30)
        go("project-row", "Billing web")
        for one in ["short", "middle", "tall"] { _ = said("start: \(one) is done.").waitForExistence(timeout: 90) }
        go("open-threads")
        comes("overview")
        rest(2)
        await film("folds") {
            thread("start: short") {
                for turn in ["opens", "closes", "opens again"] { folds("short \(turn)") }
                go("call-row", "", 3)
                rest(1.6)
                tells("a step opens")
                go("call-row", "", 3)
                rest(1.6)
                tells("a step closes")
                folds("short closes again")
            }
            thread("start: run") {
                for turn in ["opens", "closes"] {
                    go("tail", "", 4)
                    rest(1.8)
                    tells("run \(turn)")
                }
            }
            longThreads("as it is:")
        }
        leave()
        rest(1)
        leave()
        rest(1.5)
        await film("deletes") {
            opens("Five notes")
            deletes("Note 3:")
            undoes("Note 3:")
            deletes("Note 5:")
            rest(12)
            tells("Note 5 is gone")
            leave()
            rest(1.2)
            opens("Thirty notes")
            deletes("Note 28:")
            undoes("Note 28:")
            deletes("Note 29:")
            undoes("Note 29:")
            app.swipeDown(velocity: .slow)
            rest(1)
            deletes("Note 24:")
            leave()
        }
        app.terminate()
        extra = ["-filmLands", "YES"]
        try await launch()
        comes("project-row", "", 30)
        go("project-row", "Billing web")
        go("open-threads")
        comes("overview")
        rest(2)
        await film("lands") { longThreads("with the way drawn:") }
    }

    /// The top of the screen as chats with white messages under the bar open and close: as the system does it, and with
    /// each way to cover the moment before its shade is there. A green mark at the left says when the app was told that
    /// the page is there.
    func test5TheTop() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.asks)
        for (name, count) in [("Five notes", 5), ("Twelve notes", 12)] {
            let chat = try await broker.project(name)
            for i in 1...count { try await broker.chat(chat, "Note \(i): the refund export needs the charge id, the credit note and the amount.") }
        }
        let ways = [
            ("topNone", "dark", "default", "none"), ("topExact", "dark", "default", "exact"), ("topBlend", "dark", "default", "blend"),
            ("topNoneLight", "light", "default", "none"), ("topExactLight", "light", "default", "exact"), ("topBlendLight", "light", "default", "blend"),
            ("topBlendMint", "dark", "mint", "blend")
        ]
        for (name, look, accent, dim) in ways {
            extra = ["-filmDim", dim]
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

    /// Answers of 9, 26 and 80 lines, in a chat that is laid out whole and in a lazy one.
    private static var answers: String {
        let lines = { (count: Int) in
            (1...count).map { "Line \($0) of the answer: it says what was found." }.joined(separator: "\\n\\n")
        }
        return """
            {"rules":[
             {"match":["nine lines"],"steps":[{"sleep_ms":1500},{"text":"\(lines(6))"},{"sleep_ms":2500}]},
             {"match":["a whole page"],"steps":[{"sleep_ms":1500},{"text":"\(lines(17))"},{"sleep_ms":2500}]},
             {"match":["many pages"],"steps":[{"sleep_ms":1500},{"text":"\(lines(50))"},{"sleep_ms":2500}]},
             {"match":["Note"],"steps":[{"sleep_ms":1}]},
             {"match":["New event"],"steps":[{"sleep_ms":1}]}
            ]}
            """
    }

    func test6TheAnswers() async throws {
        try XCTSkipIf(wide)
        try await broker.coordinator(Self.answers)
        var chats: [String: String] = [:]
        for way in ["cap", "full", "page"] {
            for (name, count) in [("Few notes, \(way)", 5), ("Many notes, \(way)", 28)] {
                let chat = try await broker.project(name)
                chats[name] = chat
                for i in 1...count { try await broker.chat(chat, "Note \(i): the refund export needs the charge id, the credit note and the amount.") }
            }
        }
        for way in ["cap", "full", "page"] {
            extra = ["-filmRides", way]
            try await launch()
            comes("project-row", "", 30)
            rest(2)
            try await film("answers-\(way)") {
                for name in ["Few notes, \(way)", "Many notes, \(way)"] {
                    opens(name)
                    for ask in ["nine lines", "a whole page", "many pages"] {
                        try await broker.chat(chats[name] ?? "", "Tell me in \(ask).")
                        rest(6.5)
                        tells("\(name): \(ask)")
                    }
                    leave()
                    rest(1.3)
                }
            }
            app.terminate()
        }
    }

    private func otherModel() {
        go("model-capsule")
        comes("model-row", "", 60)
        rest(1.5)
        pick("model-agent", el("model-agent").value as? String == "Codex" ? "Claude Code" : "Codex")
        rest(2.5)
        print("TRIAL another agent keyboard=\(keyboardUp)")
        press(all("model-row").element(boundBy: 1))
        rest(2.5)
        print("TRIAL model picked keyboard=\(keyboardUp) capsule=\(el("model-capsule").exists ? el("model-capsule").value as? String ?? "" : "gone")")
    }

    private func swipesAway(_ id: String) {
        guard comes(id) else { return }
        let top = el(id).frame.minY / app.frame.height
        at(0.5, top + 0.02).press(forDuration: 0.05, thenDragTo: at(0.5, 0.98))
        rest(2.5)
        print("TRIAL swiped away keyboard=\(keyboardUp) sheet=\(el(id).exists)")
    }

    private func edgeBack() {
        at(0, 0.55).press(forDuration: 0.05, thenDragTo: at(0.9, 0.55))
        rest(1.5)
    }
}
