import XCTest

/// The iPhone's movements on film, one walk an area: a picture cannot show how a page gets there.
final class FilmShotsTests: WorldCase {
    override func setUp() async throws {
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    private func start() async throws {
        try await launch()
        comes("project-row", "", 30)
        rest(3)
    }

    private func edgeBack() {
        at(0, 0.55).press(forDuration: 0.05, thenDragTo: at(0.9, 0.55))
        rest(1.5)
    }

    /// The keyboard comes up twice: the first one of a run is late, as the system still loads it.
    private func writes(_ words: String, still: TimeInterval) {
        go("project-row", "Data reports")
        comes("chat-feed")
        rest(still)
        go("composer")
        skipKeyboardIntro()
        rest(still)
        keyboardAway()
        rest(still)
        go("composer")
        rest(still)
        app.typeText(words)
        rest(1)
        go("send")
        rest(4)
        keyboardAway()
        rest(still)
    }

    func test1TheChat() async throws {
        try await start()
        await film("chat") {
            writes("How many people signed up?", still: 1.5)
            app.swipeDown()
            app.swipeDown()
            rest(1)
            go("scroll-to-bottom", "", 3)
            rest(2)
            edgeBack()
        }
    }

    func test2TheChatSlowly() async throws {
        try await start()
        await film("chatSlow", slow: true) { writes("And how many stayed?", still: 6) }
    }

    func test3TheLongChatAndThePlus() async throws {
        try await start()
        await film("chatLong") {
            go("project-row", "Billing web")
            comes("chat-feed")
            rest(1.5)
            foldsQuestions()
            for _ in 0..<2 { app.swipeDown() }
            rest(1)
            go("scroll-to-bottom")
            rest(2)
            foldsQuestions()
            openPlus()
            rest(1.5)
            go("attach-recent", "", 3)
            rest(1)
            go("attach-add-photos", "", 3)
            rest(1.5)
            go("composer")
            rest(1.5)
            keyboardAway()
            rest(1)
            edgeBack()
        }
    }

    /// An open question stands where the message box is, and another one can come during the walk.
    private func foldsQuestions() {
        for _ in 0..<3 where !el("composer").exists {
            go("question-fold", "", 3)
            rest(1.5)
        }
    }

    func test4AProjectsPages() async throws {
        try await start()
        go("project-row", "Billing web")
        comes("chat-feed")
        rest(1)
        await film("project") {
            go("open-threads")
            comes("overview")
            rest(1.5)
            for page in ["files", "schedules", "files", "threads"] {
                go("overview-\(page)")
                rest(1.2)
            }
            go("thread-card", "Prepare refunds")
            comes("thread-feed")
            rest(1.5)
            go("thread-capsule")
            rest(1.5)
            go("plan-close")
            rest(1.5)
            go("calls-line", "", 3)
            rest(1.5)
            go("calls-line", "", 3)
            rest(1.5)
            go("composer")
            rest(1.5)
            keyboardAway()
            rest(1)
            leave()
            rest(1.5)
            go("thread-card", "Rename the pay button")
            comes("thread-feed")
            rest(1.5)
            edgeBack()
        }
        await film("projectSlow", slow: true) {
            go("thread-card", "Prepare refunds")
            comes("thread-feed")
            rest(3)
            go("thread-capsule")
            rest(3)
            go("plan-close")
            rest(3)
            go("composer")
            rest(6)
            keyboardAway()
            rest(5)
            leave()
            rest(4)
        }
    }

    func test5TheTabs() async throws {
        try await start()
        await film("tabs") {
            for tab in ["Inbox", "Agenda", "Machines", "Projects", "Machines"] {
                home(tab)
                rest(1)
            }
            for page in ["agents", "machines"] {
                go("machines-tab-\(page)")
                rest(1.2)
            }
            go("machine-card", "mac-studio")
            rest(1.8)
            go("machine-agents", "", 3)
            rest(1.2)
            edgeBack()
            edgeBack()
            home("Inbox")
            go("inbox-row")
            rest(1.8)
            edgeBack()
            home("Projects")
            go("open-settings")
            rest(1.5)
            go("go-advanced")
            rest(1.2)
            leave()
            rest(1.2)
            leave()
            rest(1.5)
            go("new-project-phone")
            rest(1.8)
            leave()
            rest(1.5)
        }
    }

    func test6TheMascot() async throws {
        calm = false
        try await launch()
        await film("mascot") { rest(8) }
    }

    /// Right after it opens, and up to its first message: a stack has only guessed what it has not drawn yet.
    func test7AChatOfManyScreens() async throws {
        let mobile = try await broker.projectList().first { $0["name"] as? String == "Mobile app" }?["id"] as? String ?? ""
        try await broker.coordinator(Scenarios.silent)
        try await uneven(mobile, "Mobile app")
        try await start()
        try await film("chatFar") {
            go("project-row", "Mobile app")
            comes("chat-feed")
            rest(1.5)
            for _ in 0..<4 {
                up()
                rest(0.5)
            }
            try await broker.chat(mobile, "One more for Mobile app.")
            rest(2)
            for _ in 0..<5 { app.swipeDown(velocity: .fast) }
            rest(1)
            go("scroll-to-bottom")
            rest(2)
            go("composer")
            rest(1.5)
            keyboardAway()
            rest(1.5)
            edgeBack()
        }
    }

    /// Mochi makes room for the keyboard and comes back, and leaves as the first message comes.
    func test8ANewChat() async throws {
        _ = try await broker.project("Fresh one")
        try await start()
        await film("newChat") {
            go("project-row", "Fresh one")
            comes("chat-feed")
            rest(2)
            go("composer")
            skipKeyboardIntro()
            rest(2)
            keyboardAway()
            rest(2)
            go("composer")
            rest(1.5)
            app.typeText("Hello there")
            go("send")
            rest(3)
            keyboardAway()
            rest(1.5)
        }
    }
}
