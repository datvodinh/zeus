import XCTest

/// Throwaway: does the pane still take a touch after a page was closed in it?
final class PaneProbeTests: WorldCase {
    private static var kind = 0
    private var told = 0
    override var arguments: [String] { super.arguments + ["-paneKind", "\(Self.kind)"] }

    override func setUp() async throws {
        try XCTSkipUnless(wide)
        try await super.setUp()
        landscape()
    }

    func test0() async throws { try await walk(0) }
    func test1() async throws { try await walk(1) }
    func test2() async throws { try await walk(2) }
    func test3() async throws { try await walk(3) }
    func test4() async throws { try await walk(4) }
    func test5() async throws { try await walk(5) }

    private func walk(_ kind: Int) async throws {
        Self.kind = kind
        told = 0
        try await launch(appearance: "dark")
        comes("project-row", "", 60)
        go("project-row", "Billing web")
        rest(2)
        go("open-threads")
        rest(2)
        tell("opened")
        if kind == 0 {
            plus("in a fresh pane")
            plus("after New Thread")
        }
        row("Prepare refunds", "at first")
        close()
        plus("after a thread")
        row("Prepare refunds", "again")
        close()
        tab("files", "after a thread")
        tab("threads", "after Files")
        row("Prepare refunds", "again")
        close()
        row("Update the docs", "after a thread")
        close()
        if kind == 0 {
            row("Prepare refunds", "again")
            go("thread-capsule")
            rest(1)
            go("plan-close")
            close()
            plus("after a thread and its plan")
        }
        shot("probe\(kind)", after: 1)
    }

    private func close() {
        if one("pane-back").exists { go("pane-back") }
        rest(1.5)
        tell("closed, back is \(one("pane-back").exists ? "still there" : "gone")")
    }

    private func plus(_ when: String) {
        go("new-thread")
        rest(1.5)
        let on = one("new-thread-page").exists
        said(on, "plus \(when)")
        if on { close() }
    }

    private func tab(_ name: String, _ when: String) {
        go("overview-\(name)")
        rest(1.5)
        said(one("overview-\(name)").isSelected, "tab \(name) \(when)")
    }

    private func row(_ title: String, _ when: String) {
        go("thread-card", title)
        rest(1.5)
        said(one("thread-feed").exists, "row \(when)")
    }

    private func said(_ works: Bool, _ what: String) {
        print("PROBE failed kind \(Self.kind) \(what): \(works ? "WORKS" : "NOTHING")")
        tell(what)
    }

    private func tell(_ after: String) {
        let e = el("probe-log")
        guard e.exists else {
            print("PROBE failed no log after \(after)")
            return
        }
        for line in e.label.split(separator: "\n") {
            guard let n = Int(line.prefix { $0 != " " }), n > told else { continue }
            told = n
            print("PROBE failed   \(line)")
        }
    }
}
