import XCTest

final class TrialTests: ShotCase {
    private var way = ""
    private var read = -1

    private static let asks = #"""
        {"rules":[
         {"match":["chat.message","which"],"steps":[{"mcp":"request_decision","args":{"question":"Which Stripe account is canonical for refunds?","options":["acct_1Nx · US","acct_9Qa · EU"],"recommended":0}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private func opens(_ name: String) {
        go("project-row", name)
        comes("chat-feed")
        rest(1.5)
    }

    private func tells(_ what: String) {
        for entry in el("chrome-log").label.split(separator: ";") {
            guard let ms = entry.split(separator: " ").first.flatMap({ Int($0) }), ms > read else { continue }
            read = ms
            print("TRIAL \(way) \(what) | \(entry)")
        }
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

    private func begins(_ way: String) async throws {
        self.way = way
        read = -1
        try await launch(trial: way)
        comes("project-row", "", 30)
        rest(2)
    }

    private func lands(_ words: String) {
        let line = said(words)
        let there = line.exists
        print("TRIAL \(way) lands exists=\(there) hittable=\(there && line.isHittable) frame=\(there ? line.frame : .zero) box=\(el("composer").frame) arrow=\(el("scroll-to-bottom").exists)")
    }

    func test1TheKeyboard() async throws {
        try XCTSkipIf(wide)
        let ways = ["K2", "K3", "K4"]
        try await broker.coordinator(Self.asks)
        for (name, count) in [("One note", 1), ("Five notes", 5), ("Twelve notes", 12)] {
            let p = try await broker.project(name)
            for i in 1...count { try await broker.chat(p, "Note \(i): the refund export needs the charge id, the credit note and the amount.") }
        }
        let asked = try await broker.project("A question")
        try await broker.chat(asked, "The refunds are due on Friday.")
        try await broker.chat(asked, "which account do we use?")
        for way in ways { _ = try await broker.project("Fresh \(way)") }
        for way in ways {
            try await begins(way)
            await film(way) {
                for name in ["One note", "Five notes", "Twelve notes"] {
                    opens(name)
                    keys(name)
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
                opens("Fresh \(way)")
                keys("Fresh")
                go("composer")
                rest(1.5)
                app.typeText("Hello there")
                go("send")
                rest(2)
                tells("the first message")
                keyboardAway()
                rest(2)
                tells("the first message down")
            }
        }
    }

    func test2TheArrow() async throws {
        try XCTSkipIf(wide)
        let p = try await broker.project("Mobile app")
        try await broker.coordinator(Scenarios.silent)
        try await uneven(p, "Mobile app")
        for way in ["A0", "A1", "A2", "A4", "A5"] {
            try await begins(way)
            try await film(way) {
                opens("Mobile app")
                tells("opens")
                for _ in 0..<3 {
                    up()
                    rest(0.3)
                }
                let words = "One more for \(way)."
                try await broker.chat(p, words)
                rest(1.5)
                for _ in 0..<5 { app.swipeDown(velocity: .fast) }
                rest(1)
                tells("far up")
                go("scroll-to-bottom")
                rest(2.8)
                tells("arrow after a new message")
                lands(words)
                for _ in 0..<6 { app.swipeDown(velocity: .fast) }
                rest(1)
                tells("far up again")
                go("scroll-to-bottom")
                rest(2.8)
                tells("arrow again")
                lands(words)
                keys("Mobile app")
                lands(words)
            }
        }
    }

    func test3TheGreeting() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Fresh one")
        try await begins("K2")
        await film("greetSlow", slow: true) {
            go("project-row", "Fresh one")
            comes("chat-feed")
            rest(4)
            go("composer")
            skipKeyboardIntro()
            rest(5)
            keyboardAway()
            rest(5)
        }
    }

    func test4TheFirstPages() async throws {
        try XCTSkipIf(wide)
        try await launch(signedIn: false, setup: true)
        comes("use-email", "", 30)
        await film("broker") {
            go("back")
            comes("broker-url")
            rest(2)
            go("broker-url")
            skipKeyboardIntro()
            rest(2)
            app.typeText("broker.example.com")
            rest(1)
            at(0.5, 0.2).tap()
            rest(2.5)
        }
    }
}
