import XCTest

/// The first run, and every page while it is empty, loading, offline or cannot be read, on iPhone.
final class StateShotsTests: ShotCase {
    override func setUp() async throws {
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    func testEmpty() async throws {
        try await broker.onboarded()
        try await launch()
        comes("new-project-zero", "", 30)
        shot("projectsEmpty", after: 2)
        home("Inbox")
        shot("inboxEmpty")
        await film("sleep") { rest(4) }
        home("Agenda")
        shot("agendaEmpty")
        home("Machines")
        shot("machinesEmpty")
        go("open-agents")
        shot("agentsEmpty", after: 2)
        home("Machines")
        if go("open-connections") { shot("connectionsEmpty") }

        _ = try await broker.project("Launch site")
        try await broker.oldProject(broker.project("Recipes"))
        app.terminate()
        try await launch()
        home("Projects")
        if go("project-row", "Recipes") {
            comes("choose-repository")
            shot("closesCard", after: 2)
            await film("closesCard") {
                go("choose-repository-close")
                rest(2)
            }
            shot("closedCard")
            go("project-name-capsule")
            shot("settingsCode", after: 2)
            go("project-code")
            shot("chooseRepository", after: 3)
            back(to: "project-row")
        }
        if go("project-row", "Launch site") {
            shot("firstChat", after: 2)
            go("open-threads")
            shot("threadsEmpty")
            go("overview-files")
            shot("filesEmpty")
            go("overview-schedules")
            shot("schedulesEmpty")
        }
    }

    func testLoadingOfflineAndLost() async throws {
        try await broker.onboarded()
        let project = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await broker.chat(project, "start: push the branch")
        try await eventually("a step waits", 60) { try await !broker.approvals().isEmpty }

        try await launch(state: "cold")
        shot("projectsLoading", after: 2)
        app.terminate()

        try await launch()
        comes("project-row", "", 30)
        go("project-row")
        comes("question", "", 20)
        shot("chatStep")
        go("question-option", "Allow")
        shot("chatStepHeld", after: 0.5)
        go("question-undo")
        home("Inbox")
        comes("approval-detail")
        #if os(iOS)
            XCUIDevice.shared.press(.home)
        #endif
        rest(3)
        app.terminate()

        try await launch(state: "offline", keepCache: true)
        shot("projectsOffline", after: 2)
        go("project-row")
        go("question-fold")
        words("composer", "Ship it tonight")
        go("send")
        keyboardAway()
        shot("chatOffline")
        home("Inbox")
        shot("inboxOffline")
        app.terminate()

        try await launch(state: "offline")
        shot("error", after: 3)
        app.terminate()

        try await launch(state: "error")
        home("Inbox")
        shot("inboxFailed", after: 4)
        app.terminate()

        try await launch(state: "failing")
        go("project-row")
        go("question-fold")
        words("composer", "Ship it tonight")
        go("send")
        keyboardAway()
        shot("chatFailed", after: 3)
    }
}

/// The first run, from a broker nobody owns yet to the first project, on iPhone and iPad.
final class FirstRunShotsTests: ShotCase {
    override var claims: Bool { true }

    func testFirstRun() async throws {
        landscape()
        try await launch(signedIn: false, setup: true)
        comes("use-email", "", 30)
        await film("welcome") { rest(4) }
        shot("welcome")
        go("use-email")
        words("email", "dana@example.com")
        shot("email")
        go("email-start")
        let code = try await broker.mailCode("dana@example.com")
        if comes("code") {
            app.typeText(code)
            shot("emailCode")
            go("email-finish", "", 3)
        }
        comes("add-passkey-step", "", 20)
        shot("addPasskey")
        go("no-passkey")
        shot("recovery")
        go("codes-saved")
        comes("pair", "", 20)
        shot("firstMachine")
        go("add-first-machine")
        shot("firstMachineSheet", after: 3)
        if comes("command") {
            try await broker.signIn("dana@example.com")
            try await broker.pair(el("command").label, name: "linux-02")
            comes("approve-machine", "", 90)
            shot("firstApprove")
            try await broker.stepUp()
            go("approve-add")
            shot("firstDone", after: 3)
            go("pair-done")
        }
        comes("connect", "", 30)
        shot("firstAgent", after: 2)
        go("continue")
        shot("firstProject", after: 2)
    }
}
