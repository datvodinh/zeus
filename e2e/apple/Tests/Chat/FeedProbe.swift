import XCTest

extension AppCase {
    /// What the app's probe noted of one kind (DEBUG).
    func noted(_ what: String) -> [String] {
        el("chrome-log").label.split(separator: ";").map(String.init).filter { $0.contains(" \(what) ") }
    }

    /// The chat or the thread that opened last stood at its end from the start, neither short of it nor past it.
    func openedAtItsEnd(_ name: String) async throws {
        try await eventually("the app's probe noted how \(name) opened", 10) { !self.noted("opens").isEmpty }
        let words = (noted("opens").last ?? "").split(separator: " ").compactMap { Int($0) }
        let (late, off) = words.count == 3 ? (words[1], words[2]) : (Int.max, 0)
        XCTAssertLessThanOrEqual(late, 100, "for \(late) ms \(name) stood up to \(off) points away from its end")
    }
}
