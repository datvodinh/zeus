import Foundation
import XCTest
import os

/// One test: a fresh broker, the app launched against it (signed in as the owner unless asked not to).
@MainActor
// swiftlint:disable:next final_test_case - the base class of every test case
class AppCase: XCTestCase {
    // swiftlint:disable implicitly_unwrapped_optional - XCTest fills these in setUp, before any test reads them
    var broker: Broker!
    var app: XCUIApplication!
    // swiftlint:enable implicitly_unwrapped_optional

    /// iPad and Mac runs (sidebar, inspector); iPhone otherwise.
    var wide: Bool { ProcessInfo.processInfo.environment["E2E_WIDE"] == "1" }

    /// Onboarding cases claim the workspace through the app; every other case starts with the owner made.
    var claims: Bool { false }
    var cookie = ""
    /// A stand-in GitHub with acme/web, and its App on this case's broker.
    var codeHost: Bool { false }
    /// Whether this case's broker can send mail, so people can sign in with their email.
    var mail: Bool { true }
    /// Flags for this case's broker.
    var brokerArgs: [String] { [] }
    /// Launch arguments for this case's app.
    var arguments: [String] { [] }
    /// The mascot stands still: XCTest waits for every movement to end before each touch, and the mascot's never does.
    var calm = true

    override func setUp() async throws {
        Stop.clear()
        broker = try await Broker.start(codeHost: codeHost, mail: mail, args: brokerArgs)
        if !claims { cookie = try await broker.owner() }
    }

    override func tearDown() async throws {
        app?.terminate()
        if let first = Stop.told() { record(first.issue) }
        if let broker, testRun?.hasSucceeded == false {
            let logs = XCTAttachment(string: await broker.logs())
            logs.name = "stack logs"
            logs.lifetime = .keepAlways
            add(logs)
        }
        await broker?.stop()
    }

    /// A test keeps its first failure only, and tearDown is where XCTest hears of it (Stop, below).
    override nonisolated func record(_ issue: XCTIssue) {
        if !Stop.keep(issue) { super.record(issue) }
    }

    @discardableResult
    func launch(
        signedIn: Bool = true, setup: Bool = false, state: String? = nil, slow: Double? = nil,
        keepCache: Bool = false, textSize: Int? = nil, timeMarkSeconds: Int? = nil,
        appearance: String? = nil, accent: String? = nil, trial: String? = nil
    ) async throws -> XCUIApplication {
        try Stop.check()
        let a = XCUIApplication()
        if let trial { a.launchEnvironment["E2E_TRIAL"] = trial }
        a.launchArguments += arguments
        a.launchEnvironment["E2E_BROKER_URL"] = broker.url
        if let timeMarkSeconds { a.launchEnvironment["E2E_TIME_MARK_SECONDS"] = "\(timeMarkSeconds)" }
        a.launchEnvironment["E2E_UNDO_SECONDS"] = "12"
        if let textSize { a.launchEnvironment["E2E_TEXT_SIZE"] = "\(textSize)" }
        // Dark with the default accent unless a test asks for another look (Account > Appearance).
        if let appearance { a.launchEnvironment["E2E_APPEARANCE"] = appearance }
        if let accent { a.launchEnvironment["E2E_ACCENT"] = accent }
        if let state { a.launchArguments += ["-state", state] }
        if let slow { a.launchArguments += ["-slow", "\(slow)"] }
        if keepCache { a.launchEnvironment["E2E_KEEP_CACHE"] = "1" }
        if signedIn {
            if cookie.isEmpty { cookie = try await broker.owner() }
            a.launchEnvironment["E2E_COOKIE"] = cookie
        }
        if setup { a.launchEnvironment["E2E_SETUP"] = broker.setupToken }
        if calm { a.launchEnvironment["E2E_CALM"] = "1" }
        // The notifications alert comes up in the middle of a run's first tests, and answering it can jam the test runner.
        a.launchEnvironment["E2E_NO_NOTIFICATIONS"] = "1"
        a.launch()
        app = a
        if state == nil { try await settle() }
        return a
    }

    /// The first launch on a fresh simulator can reach the broker before the simulator's network is up and land on
    /// "Can't reach your server"; Try Again until it gets through. "Connecting" shows until it knows.
    private func settle() async throws {
        let connecting = el("connecting")
        for _ in 0..<30 {
            // Leave at the first miss: a `where` would go on asking, and each query takes half a second on CI.
            guard connecting.exists else { break }
            try await Task.sleep(for: .seconds(1))
        }
        let off = el("offline")
        for _ in 0..<20 {
            guard off.exists else { break }
            try await Task.sleep(for: .seconds(1))
        }
        let cold = el("cold-offline")
        for _ in 0..<6 {
            guard cold.waitForExistence(timeout: 2) else { return }
            let retry = el("try-again")
            if retry.exists { retry.tap() }
            try await Task.sleep(for: .seconds(2))
        }
    }

    func el(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }

    /// A chat's thread: its row under the message that started it.
    func threadLink() -> XCUIElement { el("thread-chip") }

    /// The question on the page, waiting for an answer.
    func asking() -> XCUIElement { all("question").matching(NSPredicate(format: "value == 'open'")).firstMatch }

    func all(_ id: String) -> XCUIElementQuery { app.descendants(matching: .any).matching(identifier: id) }

    func text(_ s: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", s, s)).firstMatch
    }

    /// Words on the page, such as a message: its row's own id is a point in a corner, which no finger can hold.
    func said(_ words: String) -> XCUIElement {
        app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
    }

    /// Whether the element is there to act on; false once the test has failed, without waiting.
    @discardableResult
    func see(_ e: XCUIElement, _ timeout: TimeInterval = 30, file: StaticString = #filePath, line: UInt = #line) -> Bool {
        if Stop.on { return false }
        if e.waitForExistence(timeout: timeout) { return true }
        XCTFail("not found: \(e) on screen: \(screen())", file: file, line: line)
        return false
    }

    func gone(_ e: XCUIElement, _ timeout: TimeInterval = 20, file: StaticString = #filePath, line: UInt = #line) {
        if Stop.on { return }
        let p = NSPredicate(format: "exists == false")
        let r = XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: p, object: e)], timeout: timeout)
        if r != .completed { XCTFail("still there: \(e)", file: file, line: line) }
    }

    func tap(_ id: String, file: StaticString = #filePath, line: UInt = #line) {
        let e = el(id)
        if see(e, file: file, line: line) { press(e) }
    }

    /// Flips a switch at its knob, on the right of its row: a tap on a Toggle's label in a list does nothing.
    func flip(_ e: XCUIElement) {
        guard see(e) else { return }
        reach(e)
        let knob = e.switches.firstMatch
        if knob.exists { knob.tap() } else { e.coordinate(withNormalizedOffset: CGVector(dx: 0.93, dy: 0.5)).tap() }
    }

    /// Scrolls until a finger gets to it: the page is longer than the screen, and its foot lies over the last rows.
    /// XCTest calls a row behind the foot's glass hittable, and the tap then presses the foot.
    func reach(_ e: XCUIElement) {
        for _ in 0..<6 where !Stop.on && (!e.isHittable || e.frame.midY > app.frame.maxY - 130) {
            let was = e.frame.minY
            app.swipeUp(velocity: .slow)
            if e.isHittable, abs(e.frame.minY - was) < 1 { return }
        }
    }

    /// Taps an element; one XCTest reports as not hittable (a glass control at the top of a sheet) gets the touch at its
    /// centre instead, which is where a finger lands.
    func press(_ e: XCUIElement) {
        if Stop.on { return }
        if e.isHittable { e.tap() } else { e.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap() }
    }

    func type(_ id: String, _ s: String, file: StaticString = #filePath, line: UInt = #line) {
        let e = el(id)
        guard see(e, file: file, line: line) else { return }
        e.tap()
        skipKeyboardIntro()
        #if os(iOS)
            // A tap that lands while the screen is still settling (an iPad's columns sliding in) leaves the field
            // without the keyboard, and typing then fails: tap again until it has it.
            let focused = { (e.value(forKey: "hasKeyboardFocus") as? Bool) ?? false }
            for _ in 0..<4 {
                if focused() { break }
                Thread.sleep(forTimeInterval: 1)
                if !focused() { e.tap() }
            }
        #endif
        e.typeText(s)
    }

    /// Types into a field one character at a time and checks each one arrived: the simulator's keyboard can drop the
    /// second of a doubled letter ("acct" arrived as "act"), which a search test then reads as no results.
    func typeChecked(_ field: XCUIElement, _ s: String, file: StaticString = #filePath, line: UInt = #line) {
        func holds(_ want: String) -> Bool { ((field.value as? String) ?? "").hasSuffix(want) }
        var want = ""
        for ch in s {
            if Stop.on { return }
            want.append(ch)
            for attempt in 0..<2 where !holds(want) {
                field.typeText(String(ch))
                let until = Date().addingTimeInterval(2)
                while !holds(want), Date() < until { Thread.sleep(forTimeInterval: 0.1) }
                if attempt == 1, !holds(want) {
                    XCTFail("typed \"\(want)\" but the field holds \"\((field.value as? String) ?? "")\"", file: file, line: line)
                }
            }
        }
    }

    /// A fresh simulator shows the slide-to-type tip over the keyboard (not always the first time it opens); it eats
    /// the typing. The first check waits for it to slide in; later ones only look.
    private var keyboardIntroChecked = false
    func skipKeyboardIntro() {
        #if os(iOS)
            if Stop.on { return }
            let intro = app.otherElements["UIContinuousPathIntroductionView"]
            let there = keyboardIntroChecked ? intro.exists : intro.waitForExistence(timeout: 2)
            keyboardIntroChecked = true
            if there { intro.buttons["Continue"].firstMatch.tap() }
        #endif
    }

    /// Waits until a menu that grows out of what was held stands still: it takes no touch before that.
    func settled(_ e: XCUIElement, file: StaticString = #filePath, line: UInt = #line) {
        guard see(e, file: file, line: line) else { return }
        var last = CGRect.null
        for _ in 0..<20 where e.frame != last {
            last = e.frame
            Thread.sleep(forTimeInterval: 0.2)
        }
    }

    func button(_ label: String) -> XCUIElement { app.buttons[label].firstMatch }

    /// What is on screen, one element per entry, for failure messages.
    func screen() -> String {
        let lines = app.debugDescription.split(separator: "\n").map { $0.trimmingCharacters(in: .whitespaces) }
            .filter { $0.contains("identifier:") || $0.contains("label:") }
            .map { $0.replacingOccurrences(of: #"0x[0-9a-f]+, "#, with: "", options: .regularExpression) }
        return lines.prefix(70).joined(separator: " | ")
    }

    /// Waits until a condition on the broker holds.
    /// Waits for a condition; the failure names what it waited for, read when it gives up (so it can say what it saw).
    func eventually(_ what: @autoclosure () -> String, _ timeout: TimeInterval = 30, _ f: () async throws -> Bool) async throws {
        let end = Date().addingTimeInterval(timeout)
        while Date() < end {
            try Stop.check()
            if try await f() { return }
            try await Task.sleep(for: .milliseconds(300))
        }
        XCTFail("timed out: \(what())")
        throw Stop.Stopped()
    }

    /// A project's row: the list on iPhone, the sidebar elsewhere.
    func projectRow(_ name: String) -> XCUIElement {
        all("project-row").matching(NSPredicate(format: "label CONTAINS %@", name)).firstMatch
    }

    /// Opens a project's chat; `until` shows the chat is open.
    func openChat(_ name: String, until: String = "chat-feed") {
        let row = projectRow(name)
        guard see(row) else { return }
        row.tap()
        see(el(until))
    }

    /// A question panel's option, by the start of its label.
    func option(_ label: String) -> XCUIElement {
        all("question-option").matching(NSPredicate(format: "label BEGINSWITH %@", label)).firstMatch
    }

    /// One step back from a page or a sheet, as a person goes back.
    func leave() {
        for id in ["sheet-back", "sheet-close", "page-close", "pane-back"] where el(id).exists {
            press(el(id))
            return
        }
        let back = app.navigationBars.buttons.matching(identifier: "BackButton").firstMatch
        if back.exists { press(back) }
    }

    /// iPhone: goes back until the tab bar shows (every opened page hides it), then picks a tab.
    func tab(_ name: String) {
        let b = app.tabBars.buttons[name].firstMatch
        var n = 0
        while !Stop.on, !(b.exists && b.isHittable), n < 6 {
            leave()
            Thread.sleep(forTimeInterval: 0.6)
            n += 1
        }
        if see(b) { b.tap() }
    }

    /// The Inbox: its tab on iPhone, the sidebar's row elsewhere.
    func openInbox() {
        if wide { tap("side-inbox") } else { tab("Inbox") }
        see(el("inbox"))
    }

    /// The page of the machines, the agents or the connections: the Machines tab on iPhone, the sidebar's row elsewhere.
    func openMachines(_ page: String = "machines") {
        if wide { tap("side-machines") } else { tab("Machines") }
        if page == "connections", !wide {
            tap("machines-tab-agents")
            tap("open-connections")
        } else {
            tap("machines-tab-\(page)")
        }
    }

    /// The command that adds a machine, once the broker has made its code.
    func pairCommand() async throws -> String {
        see(el("command"))
        try await eventually("the command has its code") { self.el("command").label.contains("install.sh") }
        return el("command").label
    }

    /// Lets the machine that asks join. The owner's passkey is on the stack's side: confirm there, as Face ID would.
    func letIn() async throws {
        see(el("approve-machine"), 90)
        try await broker.stepUp()
        tap("approve-add")
        try await eventually("the machine is approved; on screen: \(screen())") {
            try await broker.machines().contains { $0["status"] as? String == "approved" }
        }
    }

    /// Waits until the app put this device's key on its session, so confirming asks nobody on the simulator.
    func deviceKey() async throws {
        try await eventually("the app enrolled its device key") {
            try await broker.authState()["deviceKey"] as? Bool == true
        }
    }

    /// An item of a machine's ••• menu.
    func machineMenu(_ item: String) {
        tap("machine-more")
        tap(item)
    }

    /// A project's Threads, Files or Schedules from its chat's button, or its settings from the chat's title.
    func openOverview(_ page: String = "threads") {
        if page == "settings" {
            tap("project-name-capsule")
            see(el("project-settings"))
            return
        }
        if !el("overview").exists { tap("open-threads") }
        see(el("overview"))
        if page != "threads" { tap("overview-\(page)") }
    }

    /// Settings: your row at the foot of the sidebar, your face at the top of the tab pages on iPhone.
    func openSettings() {
        if wide {
            tap("side-account")
            see(el("settings"))
            return
        }
        if Stop.on { return }
        if !(el("open-settings").exists && el("open-settings").isHittable) { tab("Projects") }
        tap("open-settings")
        see(el("settings-phone"))
    }

    /// Picks from a row's menu.
    func pick(_ id: String, _ choice: String) {
        tap(id)
        let words = button(choice)
        if see(words) { words.tap() }
    }

    /// Starts the project being made, once its machine and its repository are known.
    func startProject() async throws {
        see(el("create-project"))
        try await eventually("the project can start") { self.el("create-project").isEnabled }
        tap("create-project")
    }

    /// Whether a project's Threads list or a chat shows this thread's row.
    func threadRow(_ title: String) -> XCUIElement {
        all("thread-card").matching(NSPredicate(format: "label CONTAINS %@", title)).firstMatch
    }

    /// iPad: turned on its side, as it stands on a desk.
    func landscape() {
        #if os(iOS)
            if wide { XCUIDevice.shared.orientation = .landscapeLeft }
        #endif
    }

    /// Sends a message and puts the keyboard away, so the next tap in the feed acts (a touch outside the message box
    /// only closes the keyboard while it is up).
    func send(_ message: String, keyboardStays: Bool = false) {
        type("composer", message)
        tap("send")
        if Stop.on { return }
        let left = { (self.el("composer").value as? String ?? "").contains(String(message.prefix(12))) }
        for _ in 0..<3 {
            guard left() else { break }
            Thread.sleep(forTimeInterval: 1)
            if left(), el("send").isEnabled { el("send").tap() }
        }
        if !keyboardStays { keyboardAway() }
    }
}

/// The test on the run's first failure. XCTest stops a test from inside the failing call: with
/// `continueAfterFailure = false` at any failure, and always when a tap or a query fails inside XCTest. It runs
/// tearDown right there, where an async tearDown never starts, so the test sat until its time limit.
enum Stop {
    struct Stopped: Error, CustomStringConvertible {
        let description = "stopped at the first failed check"
    }

    /// What tearDown tells XCTest: the failure built again, so it carries nothing that stops the test.
    struct Failure: @unchecked Sendable {
        let type: XCTIssue.IssueType
        let text: String
        let detail: String?
        let context: XCTSourceCodeContext
        let error: (any Error)?
        let attachments: [XCTAttachment]

        var issue: XCTIssue {
            XCTIssue(
                type: type, compactDescription: text, detailedDescription: detail, sourceCodeContext: context,
                associatedError: error, attachments: attachments)
        }
    }

    private struct State: Sendable {
        var failed = false
        var first: Failure?
        var told = false
    }

    private static let state = OSAllocatedUnfairLock(initialState: State())

    /// So the helpers stop the test themselves: the plain ones do nothing more, the throwing ones end it.
    static var on: Bool { state.withLock { $0.failed } }

    static func clear() { state.withLock { $0 = State() } }

    static func check() throws { if on { throw Stopped() } }

    /// Holds a test's first failure for tearDown and drops the ones after it; false once tearDown has told XCTest.
    static func keep(_ issue: XCTIssue) -> Bool {
        let failure = Failure(
            type: issue.type, text: issue.compactDescription, detail: issue.detailedDescription,
            context: issue.sourceCodeContext, error: issue.associatedError, attachments: issue.attachments)
        return state.withLock { s in
            if s.told { return false }
            if !s.failed { s.first = failure }
            s.failed = true
            return true
        }
    }

    /// The failure to tell XCTest now; what fails from here on goes straight to it.
    static func told() -> Failure? {
        state.withLock { s in
            s.told = true
            defer { s.first = nil }
            return s.first
        }
    }
}
