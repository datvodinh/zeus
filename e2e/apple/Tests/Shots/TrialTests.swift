import XCTest

final class TrialTests: ShotCase {
    private var read = ""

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
