import XCTest

/// iPhone: every move between screens settles its bars at once. The app's chrome probe (DEBUG) notes on each frame
/// whether the tab bar and a navigation bar are on screen; each step here reads what the bars did after the move and
/// fails when they end wrong or take longer than a push or pop to settle.
final class TransitionTests: AppCase {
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

    /// Runs a move and checks the bars after it. Every page has its bar at the top, and the tab bar ends as `tab` says,
    /// within 700 ms of the navigation change (a push may take until its page is in place, at most 1.5 s), counted in
    /// the time the app drew. Bars that should stay never blink.
    private func step(_ name: String, tab: Bool, push: Bool = false, _ move: () -> Void) {
        let before = log()
        let last = before.last?.ms ?? 0
        move()
        Thread.sleep(forTimeInterval: 2)
        let after = log().filter { $0.ms > last }
        let mark = after.first { $0.text.hasPrefix("mark") }
        let states = after.filter { $0.text.hasPrefix("tab=") }
        let want = "tab=\(tab ? 1 : 0) nav=1"
        let prior = before.last { $0.text.hasPrefix("tab=") }?.text ?? want
        let final = states.last?.text ?? prior
        let t0 = mark?.ms ?? (after.first?.ms ?? last)
        let settle = max(0, (states.last?.ms ?? t0) - t0)
        let counts = after.compactMap { $0.text.hasPrefix("drawn ") ? Int($0.text.dropFirst(6)) : nil }
        let drawn = min(settle, (counts.last ?? 0) - (counts.first ?? 0))
        let line = after.map { "+\($0.ms - t0) \($0.text)" }.joined(separator: ", ")
        print("TRANSITION \(name): settle \(settle) ms, \(drawn) drawn, ends \(final) [\(line)]")
        if final != want { failures.append("\(name): ends \(final), want \(want) [\(line)]") }
        let shown = after.first { $0.text == "swipe on" && $0.ms >= t0 }.map { $0.ms - t0 }
        let limit = push ? min(1500, max(700, (shown ?? 0) + 100)) : 700
        if drawn > limit || settle > 1500 { failures.append("\(name): bars settle after \(settle) ms, \(drawn) drawn [\(line)]") }
        if prior == want, !states.isEmpty { failures.append("\(name): bars blink [\(line)]") }
    }

    /// A swipe back let go a third of the way: the page stays and the tab bar never shows.
    private func cancelled(_ name: String, page: XCUIElement) {
        let last = log().last?.ms ?? 0
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.55))
        from.press(
            forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.33, dy: 0.55)),
            withVelocity: .slow, thenHoldForDuration: 0.3)
        Thread.sleep(forTimeInterval: 2)
        see(page)
        let after = log().filter { $0.ms > last }
        let line = after.map(\.text).joined(separator: ", ")
        print("TRANSITION \(name): [\(line)]")
        if after.contains(where: { $0.text.hasPrefix("tab=1") }) { failures.append("\(name): the tab bar shows [\(line)]") }
        if after.contains(where: { $0.text.hasPrefix("mark") }) { failures.append("\(name): the page went back [\(line)]") }
        if let end = log().last(where: { $0.text.hasPrefix("tab=") })?.text, end != "tab=0 nav=1" {
            failures.append("\(name): ends \(end), want tab=0 nav=1 [\(line)]")
        }
    }

    /// Launch: the cover lifts onto a still tab bar.
    private func launchIsStill() {
        Thread.sleep(forTimeInterval: 2.5)
        let l = log()
        print("TRANSITION launch: [\(l.map { "\($0.ms) \($0.text)" }.joined(separator: ", "))]")
        guard let up = l.firstIndex(where: { $0.text.hasPrefix("uncovered") }) else {
            failures.append("launch: the cover never lifted")
            return
        }
        let moved = l[up...].filter { $0.text == "bar moved" }
        if let first = moved.first, let last = moved.last {
            failures.append("launch: the tab bar moves from +\(first.ms - l[up].ms) to +\(last.ms - l[up].ms) ms")
        }
    }

    /// Starts at the very edge: the simulator takes an edge swipe only from x 0.
    private func swipeBack() {
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.55))
        from.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.9, dy: 0.55)))
    }

    private func pushed(_ name: String, _ page: XCUIElement, _ move: () -> Void) {
        step(name, tab: false, push: true) {
            move()
            see(page)
        }
    }

    private func popped(_ name: String, to page: XCUIElement, tab: Bool = false, _ move: () -> Void) {
        step(name, tab: tab) {
            move()
            see(page)
        }
    }

    /// Your page covers both bars, so only how they end counts.
    private func yourPageAndBack() {
        tap("open-settings")
        see(el("settings-phone"))
        leave()
        gone(el("settings-phone"))
        Thread.sleep(forTimeInterval: 1)
        let end = log().last { $0.text.hasPrefix("tab=") }?.text ?? ""
        if end != "tab=1 nav=1" { failures.append("your page and back: ends \(end)") }
    }

    private func start() async throws -> XCUIElement {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web"])
        try await broker.upload(p, "notes.md", text: "# Notes\n")
        try await launch()
        see(el("chrome-log"))
        see(projectRow("Billing web"))
        return projectRow("Billing web")
    }

    func testBarsSettleInAProject() async throws {
        let row = try await start()
        let chat = el("chat-feed")
        let overview = el("overview")
        let thread = el("thread-feed")
        pushed("projects to chat", chat) { row.tap() }
        send("start: push the branch")
        see(asking(), 60)
        popped("chat back to projects", to: row, tab: true) { leave() }
        pushed("projects to chat again", chat) { row.tap() }
        cancelled("chat swipe let go", page: chat)
        popped("chat swipe back to projects", to: row, tab: true) { swipeBack() }
        pushed("projects to chat, third", chat) { row.tap() }

        pushed("chat to threads", overview) { tap("open-threads") }
        popped("threads back to chat", to: chat) { leave() }
        pushed("chat to threads again", overview) { tap("open-threads") }
        pushed("threads to a thread", thread) { tap("thread-card") }
        popped("thread back to threads", to: overview) { leave() }
        tap("overview-files")
        pushed("files to a folder", el("files-folder")) { tap("file-folder") }
        popped("a folder back to files", to: overview) { leave() }
        tap("overview-threads")
        popped("threads back to chat, second", to: chat) { leave() }

        let chip = threadLink()
        see(chip)
        pushed("chat to thread", thread) { press(chip) }
        popped("thread back to chat", to: chat) { leave() }
        pushed("chat to thread again", thread) { press(chip) }
        popped("thread swipe back to chat", to: chat) { swipeBack() }
        pushed("chat to thread, third", thread) { press(chip) }
        cancelled("thread swipe let go", page: thread)
        popped("thread swipe back to chat, after letting go", to: chat) { swipeBack() }

        pushed("chat to its settings", el("project-settings")) { tap("project-name-capsule") }
        popped("settings back to chat", to: chat) { leave() }
        popped("chat back to projects, after all", to: row, tab: true) { leave() }

        if !failures.isEmpty { XCTFail(failures.joined(separator: "\n")) }
    }

    func testBarsSettleOnTabsAndSheets() async throws {
        let row = try await start()
        launchIsStill()

        for round in ["first", "again"] {
            for t in ["Inbox", "Agenda", "Machines", "Projects"] {
                step("tab to \(t), \(round)", tab: true) { app.tabBars.buttons[t].firstMatch.tap() }
            }
        }
        yourPageAndBack()
        app.tabBars.buttons["Machines"].firstMatch.tap()
        let machine = el("machine-card")
        see(machine)
        pushed("machines to a machine", el("machine-detail")) { machine.tap() }
        popped("machine back to machines", to: machine, tab: true) { leave() }
        app.tabBars.buttons["Projects"].firstMatch.tap()
        pushed("projects to chat, last", el("chat-feed")) { row.tap() }
        popped("chat back to projects, last", to: row, tab: true) { leave() }

        if !failures.isEmpty { XCTFail(failures.joined(separator: "\n")) }
    }
}
