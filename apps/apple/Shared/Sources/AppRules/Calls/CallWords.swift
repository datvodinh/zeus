import Foundation

/// What a run of tool calls reads as in a thread: one gray line for the group, a title for each call, and the times
/// and results its page shows. The web app's feed/calls/words.ts writes the same words.
public enum CallWords {
    /// One thing in a group: a call, or a thought between calls with how long it took (nil while it is still open).
    public enum Entry: Sendable, Equatable {
        case call(CallFact)
        case thought(ms: Int64?)
    }

    /// A group's line: its words, whether the dots move, and "2 failed" or nothing.
    public struct Line: Sendable, Equatable {
        public var words: String
        public var running: Bool
        public var failed: String

        public init(words: String, running: Bool = false, failed: String = "") {
            self.words = words
            self.running = running
            self.failed = failed
        }
    }

    private static let verbs: [String: [String]] = [
        "Run": ["Ran", "Running"], "Read": ["Read", "Reading"], "Edit": ["Edited", "Editing"], "Write": ["Wrote", "Writing"],
        "Search": ["Searched", "Searching"], "Find": ["Found", "Finding"], "Fetch": ["Fetched", "Fetching"],
        "List": ["Listed", "Listing"], "Look": ["Looked", "Looking"], "Click": ["Clicked", "Clicking"],
        "Right-click": ["Right-clicked", "Right-clicking"], "Double-click": ["Double-clicked", "Double-clicking"],
        "Type": ["Typed", "Typing"], "Press": ["Pressed", "Pressing"], "Scroll": ["Scrolled", "Scrolling"],
        "Check": ["Checked", "Checking"], "Install": ["Installed", "Installing"], "Build": ["Built", "Building"],
        "Create": ["Created", "Creating"], "Delete": ["Deleted", "Deleting"], "Open": ["Opened", "Opening"],
        "Start": ["Started", "Starting"], "Test": ["Tested", "Testing"], "Commit": ["Committed", "Committing"],
        "Push": ["Pushed", "Pushing"], "Update": ["Updated", "Updating"], "Add": ["Added", "Adding"],
        "Remove": ["Removed", "Removing"]
    ]

    private static let fallback: [String: [String]] = [
        "execute": ["Ran", "Running"], "read": ["Read", "Reading"], "edit": ["Edited", "Editing"],
        "search": ["Searched for", "Searching for"], "fetch": ["Fetched", "Fetching"], "mcp": ["Used", "Using"]
    ]

    private static let counts: [String: [String]] = [
        "search": ["searched the code", "searched the code {n} times"], "read": ["read 1 file", "read {n} files"],
        "edit": ["edited 1 file", "edited {n} files"], "execute": ["ran 1 command", "ran {n} commands"],
        "fetch": ["fetched 1 page", "fetched {n} pages"], "mcp": ["used 1 tool", "used {n} tools"],
        "look": ["looked at the screen", "looked at the screen {n} times"], "click": ["clicked 1 time", "clicked {n} times"],
        "type": ["typed 1 time", "typed {n} times"], "scroll": ["scrolled 1 time", "scrolled {n} times"],
        "other": ["did 1 step", "did {n} steps"]
    ]

    /// A title written as an order ("Run the tests") in the past or as it happens; any other first word stays.
    public static func tense(_ title: String, now: Bool) -> String {
        let first = String(title.prefix { $0 != " " })
        guard let v = verbs[first] else { return title }
        return v[now ? 1 : 0] + title.dropFirst(first.count)
    }

    /// A call's words: its own title in the right tense, else a verb and what it acted on.
    public static func title(_ c: CallFact, now: Bool) -> String {
        if !c.title.isEmpty { return tense(c.title, now: now) }
        let named = c.kind == "read" || c.kind == "edit"
        let what = named ? String(c.object.replacingOccurrences(of: "\\", with: "/").split(separator: "/").last ?? "") : c.object
        guard let v = fallback[c.kind], !what.isEmpty else { return c.native }
        return "\(v[now ? 1 : 0]) \(what)"
    }

    private static func countKey(_ c: CallFact) -> String {
        guard c.kind == "computer" else { return counts[c.kind] == nil ? "other" : c.kind }
        let n = c.native.lowercased()
        if n.contains("screenshot") { return "look" }
        if n.contains("type") || n.contains("key") { return "type" }
        return n.contains("scroll") ? "scroll" : "click"
    }

    /// "Searched the code, read 2 files": what several calls did, counted by kind in the order each first appears.
    public static func summary(_ calls: [CallFact]) -> String {
        var order: [String] = []
        var n: [String: Int] = [:]
        for c in calls {
            let k = countKey(c)
            if n[k] == nil { order.append(k) }
            n[k, default: 0] += 1
        }
        let parts = order.map { k -> String in
            let words = counts[k] ?? ["", ""]
            let c = n[k] ?? 0
            return c == 1 ? words[0] : words[1].replacingOccurrences(of: "{n}", with: String(c))
        }
        let all = parts.joined(separator: ", ")
        return all.prefix(1).uppercased() + all.dropFirst()
    }

    /// "14s", "6m 12s", "1h 4m".
    public static func span(_ ms: Int64) -> String {
        let s = max(1, Int(ms / 1000))
        if s < 60 { return "\(s)s" }
        if s < 3600 { return "\(s / 60)m \(s % 60)s" }
        return "\(s / 3600)h \(s / 60 % 60)m"
    }

    /// How long a call took: "300 ms", "4.2 s", "1m 12s".
    public static func duration(_ ms: Int64) -> String {
        if ms < 1000 { return "\(max(0, ms)) ms" }
        return ms < 60000 ? String(format: "%.1f s", Double(ms) / 1000) : span(ms)
    }

    /// A running call's clock: "0:04".
    public static func clock(_ ms: Int64) -> String {
        let s = max(0, Int(ms / 1000))
        return String(format: "%d:%02d", s / 60, s % 60)
    }

    /// The lines a diff adds and removes.
    public static func diffCounts(_ diff: String) -> (added: Int, removed: Int) {
        var a = 0
        var d = 0
        for l in diff.split(separator: "\n", omittingEmptySubsequences: false) {
            if l.hasPrefix("+"), !l.hasPrefix("+++") { a += 1 } else if l.hasPrefix("-"), !l.hasPrefix("---") { d += 1 }
        }
        return (a, d)
    }

    public static func diffStat(_ diff: String) -> String {
        let c = diffCounts(diff)
        return "+\(c.added) \u{2212}\(c.removed)"
    }

    /// A finished call's result in a word: the lines an edit changed, the tests a command counted, its exit code.
    public static func result(_ c: CallFact) -> String {
        if !c.diff.isEmpty { return diffStat(c.diff) }
        if c.kind == "execute" {
            if let r = c.output.range(of: #"\d+ (failed|passed)"#, options: .regularExpression) { return String(c.output[r]) }
            if c.exitCode != 0 { return "exit \(c.exitCode)" }
        }
        return c.status == "failed" ? "failed" : ""
    }

    /// The words of a group's line; nil when it has nothing to show yet. A call in flight is held, not running, while
    /// the thread waits on you, and reads as done once its turn ended.
    public static func line(_ entries: [Entry], inTurn: Bool, blocked: Bool) -> Line? {
        let calls = entries.compactMap { if case .call(let c) = $0 { c } else { nil } }
        let n = calls.filter(\.failed).count
        let fail = n > 0 ? "\(n) failed" : ""
        if inTurn, let run = calls.last(where: \.running) { return Line(words: title(run, now: true), running: !blocked, failed: fail) }
        guard let first = calls.first else {
            var ms: Int64 = 0
            for e in entries {
                if case .thought(let took) = e, !(took == nil && inTurn) { ms += took ?? 1000 }
            }
            return ms > 0 ? Line(words: "Thought for \(span(ms))") : nil
        }
        return Line(words: calls.count == 1 ? title(first, now: false) : summary(calls), failed: fail)
    }
}
