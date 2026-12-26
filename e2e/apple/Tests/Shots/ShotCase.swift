import XCTest

/// Pictures for the design review: `P<board>` on iPhone, `D<board>` on iPad, each kept with the run. Only with
/// E2E_SHOTS=1. A walk goes on past what it cannot find, so one run brings back every other picture.
class ShotCase: AppCase {
    override var codeHost: Bool { true }

    override func setUp() async throws {
        try XCTSkipUnless(ProcessInfo.processInfo.environment["E2E_SHOTS"] == "1")
        try await super.setUp()
    }

    override nonisolated func record(_ issue: XCTIssue) { print("SHOTS: \(issue.compactDescription)") }

    func rest(_ seconds: TimeInterval) { Thread.sleep(forTimeInterval: seconds) }

    func shot(_ board: String, after: TimeInterval = 1) {
        rest(after)
        let picture = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        picture.name = (wide ? "D" : "P") + board
        picture.lifetime = .keepAlways
        add(picture)
    }

    /// A film of a walk, kept with the run as `P<board>.mov` or `D<board>.mov`: `films.py` records while the log is
    /// between ROLL and CUT. `slow` plays every movement ten times slower, to see what happens inside it.
    func film(_ board: String, slow: Bool = false, _ walk: @MainActor () async throws -> Void) async rethrows {
        if slow { say("SLOW:1") }
        say("ROLL:\(board)")
        rest(3)
        try await walk()
        rest(1)
        say("CUT:\(board)")
        if slow { say("SLOW:0") }
        rest(3)
    }

    /// `films.py` reads the log while the test runs, so the line must not wait in a buffer.
    private func say(_ line: String) {
        print(line)
        fflush(nil)
    }

    func one(_ id: String, _ label: String = "") -> XCUIElement {
        label.isEmpty ? el(id) : all(id).matching(NSPredicate(format: "label CONTAINS %@", label)).firstMatch
    }

    @discardableResult
    func comes(_ id: String, _ label: String = "", _ timeout: TimeInterval = 10) -> Bool {
        if one(id, label).waitForExistence(timeout: timeout) { return true }
        print("SHOTS: no \(id) \(label) on screen: \(screen())")
        return false
    }

    @discardableResult
    func go(_ id: String, _ label: String = "", _ timeout: TimeInterval = 10) -> Bool {
        guard comes(id, label, timeout) else { return false }
        press(one(id, label))
        return true
    }

    func hold(_ id: String, _ label: String = "") {
        guard comes(id, label) else { return }
        one(id, label).press(forDuration: 0.9)
    }

    func holdWords(_ words: String) {
        let line = said(words)
        if line.waitForExistence(timeout: 10) { line.press(forDuration: 0.9) } else { print("SHOTS: no words \(words): \(screen())") }
    }

    func at(_ x: CGFloat, _ y: CGFloat) -> XCUICoordinate { app.coordinate(withNormalizedOffset: CGVector(dx: x, dy: y)) }

    /// Closes an open menu or popover. An iPad's top edge is the system's own.
    func outside() {
        at(0.5, wide ? 0.065 : 0.03).tap()
        rest(1.5)
    }

    /// A touch that lands while a menu is still closing is lost: this one is given until what it opens shows.
    func turn(_ id: String, to shown: String) {
        for _ in 0..<4 where !one(shown).exists {
            go(id)
            rest(1)
        }
    }

    func back(to shown: String) {
        for _ in 0..<4 where !one(shown).exists {
            leave()
            rest(1)
        }
    }

    /// Goes back until the tab bar shows, as many times as the walk is deep.
    func home(_ name: String) {
        let button = app.tabBars.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", name)).firstMatch
        for _ in 0..<6 {
            if button.exists, button.isHittable { break }
            leave()
            rest(0.7)
        }
        if button.exists { button.tap() } else { print("SHOTS: no tab \(name): \(screen())") }
        rest(0.6)
    }

    func words(_ id: String, _ words: String) {
        guard go(id) else { return }
        skipKeyboardIntro()
        if app.keyboards.firstMatch.waitForExistence(timeout: 5) { app.typeText(words) } else { print("SHOTS: no keyboard for \(id)") }
    }
}

/// The walks of one class share one seeded broker: seeding it takes over a minute.
class WorldCase: ShotCase {
    private struct Kept {
        let broker: Broker
        let cookie: String
    }

    private static var kept: Kept?
    override var arguments: [String] { ["-gettingStarted", "done"] }

    override func setUp() async throws {
        if let kept = Self.kept {
            Stop.clear()
            broker = kept.broker
            cookie = kept.cookie
            return
        }
        do {
            try await seed()
        } catch let skip as XCTSkip {
            throw skip
        } catch {
            print("SHOTS: the workspace once more: \(error)")
            await broker?.stop()
            try await seed()
        }
    }

    private func seed() async throws {
        try await super.setUp()
        guard let broker else { return }
        try await broker.world()
        Self.kept = Kept(broker: broker, cookie: cookie)
    }

    override func tearDown() async throws {
        app?.terminate()
        broker = nil
        try await super.tearDown()
    }
}
