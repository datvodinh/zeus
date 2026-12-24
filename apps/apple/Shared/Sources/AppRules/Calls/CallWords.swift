import Foundation

public enum CallWords {
    public enum Entry: Sendable, Equatable {
        case call(CallFact)
        case thought(ms: Int64?)
    }

    public struct Line: Sendable, Equatable {
        public var words: String
        public var failed: String

        public init(words: String, failed: String = "") {
            self.words = words
            self.failed = failed
        }

        public var said: String { failed.isEmpty ? words : "\(words), \(failed)" }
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
        "Remove": ["Removed", "Removing"], "Save": ["Saved", "Saving"], "Change": ["Changed", "Changing"],
        "Merge": ["Merged", "Merging"], "Review": ["Reviewed", "Reviewing"], "Resolve": ["Resolved", "Resolving"],
        "Reopen": ["Reopened", "Reopening"], "Pause": ["Paused", "Pausing"], "Resume": ["Resumed", "Resuming"],
        "Publish": ["Published", "Publishing"], "Propose": ["Proposed", "Proposing"], "Attach": ["Attached", "Attaching"],
        "Get": ["Got", "Getting"], "Message": ["Messaged", "Messaging"], "Forward": ["Forwarded", "Forwarding"],
        "Reply": ["Replied", "Replying"], "Ask": ["Asked", "Asking"], "Wait": ["Waited", "Waiting"]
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

    public static func tense(_ title: String, now: Bool) -> String {
        let first = String(title.prefix { $0 != " " })
        guard let v = verbs[first] else { return title }
        return v[now ? 1 : 0] + title.dropFirst(first.count)
    }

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

    public static func clock(_ ms: Int64) -> String {
        let s = max(0, Int(ms / 1000))
        return String(format: "%d:%02d", s / 60, s % 60)
    }

    public static func changed(_ diff: String) -> String {
        guard !diff.isEmpty else { return "" }
        var added = 0
        var removed = 0
        for l in diff.split(separator: "\n", omittingEmptySubsequences: false) {
            if l.hasPrefix("+"), !l.hasPrefix("+++") { added += 1 } else if l.hasPrefix("-"), !l.hasPrefix("---") { removed += 1 }
        }
        return GitWords.counts(added, removed)
    }

    public static func failure(_ c: CallFact) -> String {
        guard c.failed else { return "" }
        guard c.kind == "execute", let found = c.output.firstMatch(of: /\d+ failed/) else { return "Failed" }
        return String(found.output)
    }

    public static func shown(_ entry: Entry, inTurn: Bool) -> Bool {
        if case .thought(let ms) = entry { return !(ms == nil && inTurn) }
        return true
    }

    public static func line(_ entries: [Entry], inTurn: Bool, counted: Bool) -> Line? {
        let done = entries.compactMap { entry -> CallFact? in
            guard case .call(let c) = entry, !(inTurn && c.running) else { return nil }
            return c
        }
        guard let first = done.first else {
            var ms: Int64 = 0
            for case .thought(let took) in entries where shown(.thought(ms: took), inTurn: inTurn) { ms += took ?? 1000 }
            return ms > 0 ? Line(words: "Thought for \(Fmt.took(ms))") : nil
        }
        let bad = done.count(where: \.failed)
        if done.count == 1 { return Line(words: title(first, now: false), failed: bad > 0 ? "failed" : "") }
        return Line(words: counted ? "Ran \(done.count) steps" : summary(done), failed: bad > 0 ? "\(bad) failed" : "")
    }
}
