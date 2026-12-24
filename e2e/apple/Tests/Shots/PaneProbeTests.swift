import XCTest

/// Throwaway: what lies over the pane's + after a thread was closed in it, for a finger and for accessibility.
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
        let fresh = tree("fresh", [])
        row("Prepare refunds", "at first")
        close()
        _ = tree("after a thread", fresh)
        finger("after a thread")
        row("Prepare refunds", "again")
        close()
        plus("after a thread")
        if kind == 0 {
            go("overview-files")
            rest(1.5)
            go("file-row", "refund-plan")
            rest(2)
            close()
            _ = tree("after a file", fresh)
            go("overview-threads")
            rest(1.5)
        }
        row("Update the docs", "after a thread")
        close()
        plus("after another thread")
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

    private func finger(_ when: String) {
        let at = one("new-thread").frame
        app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: at.midX, dy: at.midY)).tap()
        rest(1.5)
        let on = one("new-thread-page").exists
        said(on, "a finger at \(Int(at.midX)),\(Int(at.midY)) \(when)")
        if on { close() }
    }

    private func row(_ title: String, _ when: String) {
        go("thread-card", title)
        rest(1.5)
        said(one("thread-feed").exists, "row \(when)")
    }

    /// The elements of the pane, and which of them were not there when it was fresh.
    private func tree(_ when: String, _ before: Set<String>) -> Set<String> {
        var now: Set<String> = []
        for line in app.debugDescription.split(separator: "\n") {
            guard let from = line.range(of: "{{"), let to = line.range(of: "}}") else { continue }
            let n = line[from.upperBound..<to.lowerBound].split { !"0123456789.-".contains($0) }.compactMap { Double($0) }
            guard n.count == 4, n[0] >= 800, n[2] < 420 else { continue }
            let kind = line.trimmingCharacters(in: .whitespaces).prefix { $0 != "," }
            let rest = line[to.upperBound...].prefix(110)
            let words = "\(kind) \(n.map { Int($0) }) \(rest)"
            now.insert(words)
            let covers = n[0] <= 1138 && n[0] + n[2] >= 1138 && n[1] <= 56 && n[1] + n[3] >= 56
            if before.isEmpty ? covers : !before.contains(words) { print("PROBE failed tree \(Self.kind) \(when)\(covers ? " OVER" : ""): \(words)") }
        }
        return now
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
