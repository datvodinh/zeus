import XCTest

/// iPhone: every move between screens settles its bars at once. The app's chrome probe (DEBUG) notes on each frame
/// whether the tab bar and a navigation bar are on screen; each step here reads what the bars did after the move and
/// fails when they end wrong or take longer than a push or pop to settle.
final class TransitionTests: ShotCase {
    private struct Entry {
        let ms: Int
        let text: String
    }

    private var failures: [String] = []

    private func log() -> [Entry] {
        let raw = el("chrome-log").label
        return raw.split(separator: ";").compactMap { part in
            let s = part.trimmingCharacters(in: .whitespaces)
            guard let sp = s.firstIndex(of: " "), let ms = Int(s[..<sp]) else { return nil }
            return Entry(ms: ms, text: String(s[s.index(after: sp)...]))
        }
    }

    /// Runs a move and checks the bars after it: they end as `tab` and `nav` say, within `limit` ms of the
    /// navigation change, and bars that should stay never blink.
    private func step(_ name: String, tab: Bool, nav: Bool, limit: Int = 700, _ move: () -> Void) {
        let before = log()
        let last = before.last?.ms ?? 0
        move()
        Thread.sleep(forTimeInterval: 2)
        let after = log().filter { $0.ms > last }
        let mark = after.first { $0.text.hasPrefix("mark") }
        let states = after.filter { $0.text.hasPrefix("tab=") }
        let want = "tab=\(tab ? 1 : 0) nav=\(nav ? 1 : 0)"
        let prior = before.last { $0.text.hasPrefix("tab=") }?.text ?? want
        let final = states.last?.text ?? prior
        let t0 = mark?.ms ?? (after.first?.ms ?? last)
        let settle = max(0, (states.last?.ms ?? t0) - t0)
        let line = after.map { "+\($0.ms - t0) \($0.text)" }.joined(separator: ", ")
        print("TRANSITION \(name): settle \(settle) ms, ends \(final) [\(line)]")
        if final != want { failures.append("\(name): ends \(final), want \(want) [\(line)]") }
        if settle > limit { failures.append("\(name): bars settle after \(settle) ms [\(line)]") }
        if prior == want, !states.isEmpty { failures.append("\(name): bars blink [\(line)]") }
    }

    /// A swipe back let go a third of the way: the page stays and the tab bar never shows.
    private func cancelled(_ name: String, nav: Bool, page: XCUIElement) {
        let last = log().last?.ms ?? 0
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.01, dy: 0.55))
        from.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.33, dy: 0.55)),
                   withVelocity: .slow, thenHoldForDuration: 0.3)
        Thread.sleep(forTimeInterval: 2)
        see(page)
        let after = log().filter { $0.ms > last }
        let line = after.map(\.text).joined(separator: ", ")
        print("TRANSITION \(name): [\(line)]")
        if after.contains(where: { $0.text.hasPrefix("tab=1") }) { failures.append("\(name): the tab bar shows [\(line)]") }
        if after.contains(where: { $0.text.hasPrefix("mark") }) { failures.append("\(name): the page went back [\(line)]") }
        let want = "tab=0 nav=\(nav ? 1 : 0)"
        if let end = log().last(where: { $0.text.hasPrefix("tab=") })?.text, end != want {
            failures.append("\(name): ends \(end), want \(want) [\(line)]")
        }
    }

    /// Launch: the cover lifts onto a still tab bar, and building the tabs behind it plays no page's entrance.
    private func launchIsStill() {
        Thread.sleep(forTimeInterval: 2.5)
        let l = log()
        print("TRANSITION launch: [\(l.map { "\($0.ms) \($0.text)" }.joined(separator: ", "))]")
        guard let up = l.firstIndex(where: { $0.text.hasPrefix("uncovered") }) else { return failures.append("launch: the cover never lifted") }
        let moved = l[up...].filter { $0.text == "bar moved" }
        if let first = moved.first, let last = moved.last {
            failures.append("launch: the tab bar moves from +\(first.ms - l[up].ms) to +\(last.ms - l[up].ms) ms")
        }
        if l.contains(where: { $0.text.hasPrefix("scene ") }) { failures.append("launch: a page's entrance played") }
    }

    private func swipeBack() {
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.01, dy: 0.55))
        from.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.9, dy: 0.55)))
    }

    func testSwipeDiag() async throws {
        executionTimeAllowance = 300
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web"])
        try await launch()
        let row = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", "Billing web")).firstMatch
        see(row)
        row.tap()
        see(el("composer"))
        send("start: push the branch")
        see(needsYou(), 60)
        hideKeyboard()
        let chip = threadLink()
        func go(_ name: String, x: CGFloat, y: CGFloat, hold: TimeInterval, v: XCUIGestureVelocity, wait: TimeInterval) {
            if !el("thread-back").exists { press(chip); see(el("thread-back")) }
            Thread.sleep(forTimeInterval: wait)
            let last = log().last?.ms ?? 0
            app.coordinate(withNormalizedOffset: CGVector(dx: x, dy: y))
                .press(forDuration: hold, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.9, dy: y)), withVelocity: v, thenHoldForDuration: 0)
            Thread.sleep(forTimeInterval: 1.5)
            print("DIAG \(name): popped=\(!el("thread-back").exists) [\(log().filter { $0.ms > last }.map(\.text).joined(separator: ", "))]")
        }
        go("x0.01 wait2", x: 0.01, y: 0.55, hold: 0.05, v: .default, wait: 2)
        print("DIAG log \(log().suffix(12).map { "\($0.ms) \($0.text)" }.joined(separator: "; "))")
        go("x0.01 wait4", x: 0.01, y: 0.55, hold: 0.05, v: .default, wait: 4)
        go("x0 wait2", x: 0, y: 0.55, hold: 0.05, v: .default, wait: 2)
        go("x0 hold0", x: 0, y: 0.55, hold: 0, v: .fast, wait: 2)
        go("x0.01 y0.3", x: 0.01, y: 0.3, hold: 0.05, v: .default, wait: 2)
        go("x0.03", x: 0.03, y: 0.3, hold: 0.05, v: .default, wait: 2)
        go("x0.3 content", x: 0.3, y: 0.3, hold: 0.05, v: .default, wait: 2)
    }

    func testBarsSettleInAProject() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web"])
        try await broker.upload(p, "notes.md", text: "# Notes\n")
        try await launch()
        see(el("chrome-log"))
        let row = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", "Billing web")).firstMatch
        see(row)

        step("projects to chat", tab: false, nav: true) { row.tap(); see(el("composer")) }
        send("start: push the branch")
        see(needsYou(), 60)
        hideKeyboard()
        step("chat back to projects", tab: true, nav: true) { backFrom("Billing web"); see(row) }
        step("projects to chat again", tab: false, nav: true) { row.tap(); see(el("composer")) }
        hideKeyboard()
        cancelled("chat swipe let go", nav: true, page: el("composer"))
        step("chat swipe back to projects", tab: true, nav: true) { swipeBack(); see(row) }
        step("projects to chat, third", tab: false, nav: true) { row.tap(); see(el("composer")) }
        hideKeyboard()

        step("chat to overview", tab: false, nav: true) { tap("open-threads"); see(el("overview")) }
        step("overview back to chat", tab: false, nav: true) { backFrom("Overview"); see(el("composer")) }
        step("chat to overview again", tab: false, nav: true) { tap("open-threads"); see(el("overview")) }
        let asking = el("overview-asking")
        step("overview to thread", tab: false, nav: false) { see(asking); asking.tap(); see(el("thread-feed")) }
        step("thread back to overview", tab: false, nav: true) { tap("thread-back"); see(el("overview")) }
        step("overview to all files", tab: false, nav: true) { panelTab("Files"); tap("overview-all-files"); see(el("files-root")) }
        step("all files back to overview", tab: false, nav: true) { backFrom("Files"); see(el("overview")) }
        panelTab("Threads")
        step("overview back to chat, second", tab: false, nav: true) { backFrom("Overview"); see(el("composer")) }

        let chip = threadLink()
        step("chat to thread", tab: false, nav: false) { see(chip); press(chip); see(el("thread-feed")) }
        step("thread back to chat", tab: false, nav: true) { tap("thread-back"); see(el("composer")) }
        step("chat to thread again", tab: false, nav: false) { press(chip); see(el("thread-feed")) }
        step("thread swipe back to chat", tab: false, nav: true) { swipeBack(); see(el("project-name-capsule")) }
        step("chat to thread, third", tab: false, nav: false) { press(chip); see(el("thread-feed")) }
        cancelled("thread swipe let go", nav: false, page: el("thread-feed"))
        step("thread swipe back to chat, after letting go", tab: false, nav: true) { swipeBack(); see(el("project-name-capsule")) }
        hideKeyboard()

        step("settings sheet over chat", tab: false, nav: true) {
            tap("project-name-capsule"); see(el("project-settings")); tap("settings-close"); gone(el("project-settings"))
        }
        step("chat back to projects, after all", tab: true, nav: true) { backFrom("Billing web"); see(row) }

        if !failures.isEmpty { XCTFail(failures.joined(separator: "\n")) }
    }

    func testBarsSettleOnTabsAndSheets() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web"])
        try await launch()
        see(el("chrome-log"))
        let row = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", "Billing web")).firstMatch
        see(row)
        launchIsStill()

        for round in ["first", "again"] {
            for t in ["Inbox", "Schedules", "Machines", "Projects"] {
                let seen = log().last?.ms ?? 0
                step("tab to \(t), \(round)", tab: true, nav: true) { app.tabBars.buttons[t].firstMatch.tap() }
                if t == "Schedules", round == "first", !log().contains(where: { $0.ms > seen && $0.text == "scene schedules" }) {
                    failures.append("Schedules, first visit: its entrance did not play")
                }
            }
        }
        step("account sheet", tab: true, nav: true) {
            tap("open-account"); see(el("settings-phone")); dismissSheet(); gone(el("settings-phone"))
        }
        app.tabBars.buttons["Machines"].firstMatch.tap()
        let machine = el("machine-card")
        step("machines to a machine", tab: true, nav: true) { see(machine); machine.tap() }
        step("machine back to machines", tab: true, nav: true) { back(); see(machine) }
        app.tabBars.buttons["Projects"].firstMatch.tap()
        step("projects to chat, last", tab: false, nav: true) { row.tap(); see(el("composer")) }
        hideKeyboard()
        step("chat back to projects, last", tab: true, nav: true) { backFrom("Billing web"); see(row) }

        if !failures.isEmpty { XCTFail(failures.joined(separator: "\n")) }
    }
}
