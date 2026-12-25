import XCTest

/// The design's phone screens, one walk an area, all in the same workspace (`Broker.world`).
final class PhoneShotsTests: WorldCase {
    override func setUp() async throws {
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    private func chat(_ name: String = "Billing web") {
        home("Projects")
        go("project-row", name)
        comes("chat-feed")
    }

    private func threads() {
        chat()
        go("open-threads")
        comes("overview")
    }

    private func thread(_ title: String) {
        threads()
        go("thread-card", title)
        comes("thread-feed")
    }

    func test1ProjectsSearchAndChat() async throws {
        try await launch()
        comes("project-row", "", 30)
        shot("projects")
        hold("project-row", "Billing web")
        shot("projectMenu")
        outside()

        chat()
        shot("chat", after: 2)
        app.swipeDown()
        app.swipeDown()
        shot("chatUp")
        go("scroll-to-bottom")
        go("question-fold")
        openPlus()
        shot("chatAttach", after: 2)
        if go("attach-recent") { shot("chatPhotos") }
        leave()
        go("composer")
        skipKeyboardIntro()
        shot("chatWriting", after: 2)
        if go("model-capsule") {
            comes("model-list")
            shot("model", after: 2)
            leave()
        }
        keyboardAway()
        holdWords("The plan and the list")
        shot("chatMenu")
        if go("message-reply") {
            shot("chatReply")
            words("composer", "Send it to finance too")
            shot("chatTyping")
            keyboardAway()
            go("chip-cancel")
        }
        shot("chatDraft")
        chat("Payments")
        shot("chatChoice")
        go("question-option", "EU")
        shot("chatHeld", after: 0.5)
        rest(13)
        shot("chatAnswered")

        home("Search")
        shot("searchBlank")
        let field = app.searchFields.firstMatch
        if field.waitForExistence(timeout: 5) {
            field.tap()
            skipKeyboardIntro()
            field.typeText("refund")
            shot("search", after: 3)
            field.typeText("zebra")
            shot("searchNone", after: 2)
        }
    }

    func test2ThreadsAndTheirWork() async throws {
        try await launch()
        comes("project-row", "", 30)
        threads()
        shot("threads")
        hold("thread-card", "Prepare refunds")
        shot("threadMenu")
        outside()
        turn("overview-files", to: "files-root")
        shot("files", after: 2)
        go("overview-schedules")
        shot("projectSchedules")
        go("overview-threads")
        go("new-thread")
        shot("newThread")
        leave()

        thread("Prepare refunds")
        shot("thread", after: 2)
        go("thread-capsule")
        shot("threadPlan")
        go("plan-close")
        if go("calls-line") {
            shot("threadSteps")
            go("call-group", "", 3)
            if go("call-row", "", 3) { shot("threadStepOpen") }
        }
        go("composer")
        shot("threadWriting", after: 2)
        keyboardAway()
        go("thread-more")
        shot("threadMore")
        if go("toggle-details") { shot("details") } else { outside() }

        thread("Update the docs")
        shot("threadDone")
        thread("Match the receipts")
        shot("threadFailed")
        thread("Fix Safari checkout")
        shot("threadCheckout")
        thread("Trim the receipt emails")
        shot("threadWorking")
        thread("Check the checkout screen")
        shot("threadScreen", after: 3)
        if go("open-screen") {
            shot("live", after: 4)
            leave()
        }

        home("Machines")
        go("machines-tab-machines")
        if go("machine-card", "mac-studio"), go("machine-screen") {
            shot("screenOff", after: 2)
            if one("desktop-open").exists { go("desktop-open") }
            for _ in 0..<40 where !one("desktop-control").isEnabled { rest(1) }
            if go("desktop-control") {
                shot("control", after: 4)
                if go("control-keyboard") { shot("controlKeys") }
                go("control-keyboard")
                go("hand-back")
            }
        }
    }

    func test3FilesArtifactsAndChanges() async throws {
        try await launch()
        comes("project-row", "", 30)
        threads()
        turn("overview-files", to: "files-root")
        if go("file-folder", "Outputs") {
            shot("filesFolder")
            if go("file-row", "refund-plan") {
                shot("file", after: 2)
                go("file-more")
                shot("fileMore")
                outside()
                back(to: "files-folder")
            }
            if go("file-row", "refunds.csv") {
                shot("table", after: 2)
                back(to: "files-folder")
            }
            back(to: "files-root")
        }
        app.swipeUp()
        shot("filesEnd")
        for (title, board) in [
            ("Q4 plan", "artifact"), ("Weekly signups", "artifactChart"), ("Refund flow", "artifactDiagram"), ("Regions", "artifactTable"),
            ("Launch shots", "artifactMedia")
        ] where go("artifact-open", title, 5) {
            shot(board, after: 2)
            back(to: "files-root")
        }

        thread("Rename the pay button")
        shot("threadPull")
        if go("pull-row") {
            shot("change", after: 3)
            app.swipeUp()
            shot("changeLines")
            hold("diff-line")
            shot("changeHeld")
            outside()
            go("merge")
            shot("changeUndo", after: 0.5)
            rest(13)
            shot("changeMerged")
        }
        chat()
        app.swipeDown()
        app.swipeDown()
        shot("chatArtifacts")
    }

    func test4InboxAgendaAndMachines() async throws {
        try await broker.asksToJoin("mac-mini")
        try await launch()
        comes("project-row", "", 30)
        home("Inbox")
        shot("inbox", after: 2)
        if go("inbox-row", "", 3) { shot("inboxItem") }
        home("Inbox")
        if go("inbox-row", "mac-mini", 3) { shot("inboxMachine") }

        home("Agenda")
        shot("agenda", after: 2)
        app.swipeUp()
        shot("agendaEnd")
        app.swipeDown()
        rest(1.5)
        if go("agenda-row", "Nightly backup") {
            shot("schedule", after: 2)
            go("schedule-more")
            shot("scheduleMore")
            if go("pause") { shot("schedulePaused") } else { outside() }
            if go("run-row") { shot("runLog", after: 2) }
        }
        home("Agenda")
        if go("new-schedule") {
            shot("newSchedule")
            reach(one("schedule-advanced"))
            go("schedule-advanced")
            shot("newScheduleMore")
        }

        home("Machines")
        go("machines-tab-machines")
        shot("machines", after: 3)
        if go("machine-card", "mac-studio") {
            shot("machine", after: 3)
            app.swipeUp()
            shot("machineEnd")
            if go("machine-agents") {
                shot("machineAgents")
                leave()
            }
            app.swipeDown()
            go("machine-more")
            shot("machineMore")
            if go("machine-details") {
                shot("machineDetails")
                app.swipeUp()
                shot("machineDetailsEnd")
            } else {
                outside()
            }
        }
        home("Machines")
        if go("machine-card", "windows-pc") { shot("machineOff") }
        home("Machines")
        if go("machine-card", "mac-mini") {
            shot("approve")
            if go("approve-agents") { shot("approveAgents") }
        }
        home("Machines")
        if go("add-machine") { shot("addMachine", after: 2) }
        home("Machines")
        go("machines-tab-agents")
        shot("agents", after: 2)
        if go("agent-row") { shot("agent", after: 2) }
        home("Machines")
        if go("agent-row", "Codex"), go("agent-sign-in") {
            comes("sign-in-code")
            shot("signIn", after: 2)
            leave()
        }
        home("Machines")
        if go("open-connections") {
            shot("connections")
            if go("connection-row", "stripe") {
                shot("connection")
                leave()
            }
            if go("add-connection") { shot("newConnection") }
        }
    }

    func test5SettingsAndProjects() async throws {
        try await launch()
        comes("project-row", "", 30)
        go("open-settings")
        shot("account", after: 2)
        for page in ["accounts", "notifications", "approvals", "network", "backup", "advanced"] where go("go-\(page)") {
            shot("settings-\(page)")
            if page == "backup", go("backup-on") {
                shot("phrase", after: 2)
                go("phrase-saved")
                rest(1)
            }
            leave()
        }
        leave()

        chat()
        if go("project-name-capsule") {
            shot("projectSettings")
            if go("project-look") {
                shot("mochiPicker")
                go("rack-item")
                shot("mochiItems")
                leave()
            }
            if go("project-machines") {
                shot("projectMachines")
                leave()
            }
            if go("project-coordinator") {
                shot("runsOn")
                leave()
            }
        }
        home("Projects")
        if go("new-project-phone") {
            shot("newProject", after: 2)
            if go("project-code") { shot("newProjectCode", after: 2) }
        }
    }

    func test6Light() async throws {
        try await launch(appearance: "light")
        comes("project-row", "", 30)
        shot("projects-light")
        chat()
        shot("chat-light", after: 2)
        thread("Prepare refunds")
        shot("thread-light", after: 2)
        thread("Rename the pay button")
        if go("pull-row") { shot("change-light", after: 3) }
        home("Inbox")
        shot("inbox-light", after: 2)
        home("Agenda")
        shot("agenda-light", after: 2)
        home("Machines")
        go("machines-tab-machines")
        shot("machines-light", after: 3)
        if go("machine-card", "mac-studio") { shot("machine-light", after: 2) }
        home("Machines")
        go("machines-tab-agents")
        shot("agents-light")
        go("open-settings")
        shot("account-light", after: 2)
    }

    func test7LargeText() async throws {
        try await launch(textSize: 4)
        comes("project-row", "", 30)
        shot("projectsLarge")
        chat()
        shot("chatLarge", after: 2)
        thread("Prepare refunds")
        shot("threadLarge", after: 2)
        home("Inbox")
        shot("inboxLarge", after: 2)
        home("Machines")
        go("machines-tab-machines")
        shot("machinesLarge", after: 2)
        go("open-settings")
        shot("large", after: 2)
    }
}
