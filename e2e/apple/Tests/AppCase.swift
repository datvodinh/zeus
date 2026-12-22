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
    /// Flags for this case's broker.
    var brokerArgs: [String] { [] }

    override func setUp() async throws {
        Stop.clear()
        broker = try await Broker.start(codeHost: codeHost, args: brokerArgs)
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
        appearance: String? = nil, accent: String? = nil
    ) async throws -> XCUIApplication {
        try Stop.check()
        let a = XCUIApplication()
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
        // The notifications alert comes up in the middle of a run's first tests, and answering it can jam the test runner.
        a.launchEnvironment["E2E_NO_NOTIFICATIONS"] = "1"
        a.launch()
        app = a
        if state == nil { try await settle() }
        return a
    }

    /// The first launch on a fresh simulator can reach the broker before the simulator's network is up and land on
    /// "Can't reach server"; Try Again until it gets through. "Connecting to your machines" shows until it knows.
    private func settle() async throws {
        let connecting = el("connecting")
        for _ in 0..<30 {
            // Leave at the first miss: a `where` would go on asking, and each query takes half a second on CI.
            guard connecting.exists else { break }
            try await Task.sleep(for: .seconds(1))
        }
        let off = el("offline")
        for _ in 0..<10 {
            guard off.exists else { break }
            off.tap()
            try await Task.sleep(for: .seconds(2))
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

    /// A chat's thread: its chip, or the connector above the question it asks (which stands in for the chip).
    func threadLink() -> XCUIElement {
        app.descendants(matching: .any).matching(
            NSPredicate(
                format: "identifier == 'thread-chip' OR (identifier == 'connector' AND label CONTAINS[c] 'asks')")
        ).firstMatch
    }

    /// A chat's waiting thread: its connector line, which says it needs you.
    func needsYou() -> XCUIElement {
        app.descendants(matching: .any).matching(
            NSPredicate(
                format: "(identifier == 'thread-chip' AND label CONTAINS[c] 'needs you') OR (identifier == 'connector' AND label CONTAINS[c] 'asks')")
        ).firstMatch
    }

    func all(_ id: String) -> XCUIElementQuery { app.descendants(matching: .any).matching(identifier: id) }

    func text(_ s: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", s, s)).firstMatch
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
        let knob = e.switches.firstMatch
        if knob.exists { knob.tap() } else { e.coordinate(withNormalizedOffset: CGVector(dx: 0.93, dy: 0.5)).tap() }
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

    /// Opens a project's chat: its row in Projects on iPhone, the sidebar elsewhere; `until` shows the chat is open.
    func openChat(_ name: String, until: String = "composer") {
        let row = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", name)).firstMatch
        guard see(row) else { return }
        row.tap()
        see(el(until))
    }

    /// A question panel's option, by the start of its label.
    func option(_ label: String) -> XCUIElement {
        all("question-option").matching(NSPredicate(format: "label BEGINSWITH %@", label)).firstMatch
    }

    /// iPhone: goes back until the tab bar shows (chat, thread and approval screens hide it), then picks a tab.
    func tab(_ name: String) {
        let b = app.tabBars.buttons[name].firstMatch
        var n = 0
        while !Stop.on, !(b.exists && b.isHittable), n < 5 {
            let back = app.navigationBars.buttons.firstMatch
            if el("thread-back").exists { el("thread-back").tap() } else if back.exists { back.tap() }
            Thread.sleep(forTimeInterval: 0.6)
            n += 1
        }
        if see(b) { b.tap() }
    }

    /// The Inbox: its tab on iPhone, the sidebar row elsewhere.
    func openInbox() {
        if wide {
            tap("side-inbox")
        } else {
            tab("Inbox")
        }
        see(el("inbox-list"))
    }

    /// iPhone: the Machines tab, or its Agents page, or the Connections page from the plus menu.
    func openMachines(_ page: String = "machines") {
        tab("Machines")
        if page == "credentials" { openConnections() } else if page != "machines" { tap("open-\(page)") }
    }

    /// iPhone: the plus menu's Connections, from the Machines tab.
    func openConnections() {
        tap("machines-plus")
        tap("open-credentials")
    }

    /// Opens the Add Machine sheet: the plus menu on iPhone, the plus on the desk.
    func addMachine() {
        if wide {
            tap("add-machine")
        } else {
            tap("machines-plus")
            tap("menu-add-machine")
        }
    }

    /// A machine's page: an item of its ••• menu on iPhone, a row on the desk.
    func machineMenu(_ item: String) {
        if !wide { tap("machine-menu") }
        tap(item)
    }

    /// Picks a segment of the segmented control on screen.
    func segment(_ name: String) {
        let s = app.segmentedControls.buttons[name]
        if see(s) { s.tap() }
    }

    /// iPhone: a project's Overview from the chat's threads button, on Threads, Files or Schedules; Settings opens from
    /// the chat's title capsule.
    func openOverview(_ page: String = "threads") {
        if page == "settings" {
            tap("project-name-capsule")
            see(el("project-settings"))
            return
        }
        tap("open-threads")
        see(el("overview"))
        if page != "threads" { panelTab(page.prefix(1).uppercased() + page.dropFirst()) }
    }

    /// The Overview's segmented control: Threads, Files, Schedules.
    func panelTab(_ name: String) {
        let b = app.segmentedControls.buttons[name].firstMatch
        if see(b) { b.tap() }
    }

    /// Settings: the account menu at the foot of the sidebar (Mac and iPad, "Settings…"), the Account sheet from the
    /// Projects avatar (iPhone).
    func openSettings() {
        if wide {
            tap("account-menu")
            let item = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Settings'")).firstMatch
            if see(item) { item.tap() }
            return
        }
        if Stop.on { return }
        if !(el("open-account").exists && el("open-account").isHittable) { tab("Projects") }
        tap("open-account")
        see(el("settings-phone"))
    }

    /// Back from the screen with this title.
    func backFrom(_ title: String) {
        let b = app.navigationBars[title].buttons["BackButton"].firstMatch
        if see(b) { b.tap() }
    }

    /// The photo library prompt the composer's + asks once: full access.
    func allowPhotos() {
        #if os(iOS)
            if Stop.on { return }
            let board = XCUIApplication(bundleIdentifier: "com.apple.springboard")
            let allow = board.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Allow")).firstMatch
            if allow.waitForExistence(timeout: 4) { allow.tap() }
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

    /// What tearDown tells XCTest, built again so it carries nothing that stops the test.
    struct Failure: Sendable {
        let type: Int
        let text: String
        let detail: String?
        let file: String?
        let line: Int

        var issue: XCTIssue {
            let at = file.map { XCTSourceCodeLocation(filePath: $0, lineNumber: line) }
            return XCTIssue(
                type: XCTIssue.IssueType(rawValue: type) ?? .assertionFailure, compactDescription: text,
                detailedDescription: detail, sourceCodeContext: XCTSourceCodeContext(location: at))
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
        let at = issue.sourceCodeContext.location
        let failure = Failure(
            type: issue.type.rawValue, text: issue.compactDescription, detail: issue.detailedDescription,
            file: at?.fileURL.path, line: at?.lineNumber ?? 0)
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
