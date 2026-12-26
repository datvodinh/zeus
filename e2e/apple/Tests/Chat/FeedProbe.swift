import XCTest

/// How a feed made room: from where to where its middle went, in how many places it stood between, and how many heights it
/// had between its old one and its new one.
struct FeedRoom {
    let from: Int
    let to: Int
    let places: Int
    let heights: Int
}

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

    /// How the feed on screen makes room for what `does` does.
    func room(_ what: String, within: TimeInterval = 10, _ does: () async throws -> Void) async throws -> FeedRoom? {
        let last = noted("fold").last
        try await does()
        try await eventually("the app's probe noted how \(what)", within) { self.noted("fold").last != last }
        let at = (noted("fold").last ?? "").split(separator: " ").compactMap { Int($0) }
        XCTAssertEqual(at.count, 5, "the probe said \(noted("fold"))")
        return at.count == 5 ? FeedRoom(from: at[1], to: at[2], places: at[3], heights: at[4]) : nil
    }

    /// The feed on screen, the one under it and one that has just left may be in memory, and none you left before.
    /// `line` is what the probe had noted before the last one opened.
    func letsGoOfFeedsYouLeft(since line: String?) async throws {
        try await eventually("the app's probe counted its feeds", 10) { self.noted("feeds").last != line }
        let feeds = noted("feeds").last?.split(separator: " ").last.flatMap { Int($0) } ?? .max
        XCTAssertLessThanOrEqual(feeds, 3, "\(feeds) feeds are in memory")
    }
}
