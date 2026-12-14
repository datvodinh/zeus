import Foundation

/// The Connections page's words (connectors P8): where a connection is allowed, never its leases, and what each
/// Revoke and Delete takes away. The GitHub token is not a connection: it sits with the GitHub sign-in.
public enum ConnectionWords {
    public static let noThread =
        "No thread has it. A thread asks you the first time it needs it, and a schedule gets it when you save it naming it."
    public static let keeps = "A thread keeps it until it resolves. A new thread asks you the first time it needs it."
    public static let empty = "A connection is an outside system your agents use: what it is for, and its values."

    /// The list shows connections only.
    public static func listed(kind: String) -> Bool { kind == "connection" }

    public static func allowedIn(threads: Int, schedules: Int) -> String {
        let parts = [count(threads, "thread"), count(schedules, "schedule")].compactMap(\.self)
        return parts.isEmpty ? "Not allowed anywhere yet" : "Allowed in " + parts.joined(separator: " · ")
    }

    /// The first line of what it is for that has words, trimmed.
    public static func firstLine(_ description: String) -> String {
        description.split(whereSeparator: \.isNewline)
            .map { $0.trimmingCharacters(in: .whitespaces) }
            .first { !$0.isEmpty } ?? ""
    }

    public static func thread(project: String, sinceMs: Int64, now: Int64 = Fmt.nowMs()) -> String {
        line(project, "thread", sinceMs > 0 ? "allowed \(ago(sinceMs, now: now))" : "")
    }

    public static func schedule(project: String, sinceMs: Int64, now: Int64 = Fmt.nowMs()) -> String {
        line(project, "schedule", sinceMs > 0 ? "saved \(lowerDay(Fmt.day(sinceMs, now: now)))" : "")
    }

    public static func revokeTitle(name: String, thread: String) -> String { "Revoke \(name) in \u{201C}\(thread)\u{201D}?" }

    public static func revokeMessage(name: String) -> String {
        "Its run stops and its file goes. The thread asks you again the next time it needs \(name)."
    }

    public static func revokeAllTitle(name: String) -> String { "Revoke \(name) everywhere?" }

    public static func revokeAllMessage(threads: Int) -> String {
        let lose = threads == 1 ? "1 thread loses it and asks again" : "\(threads) threads lose it and ask again"
        return "\(lose). Schedules that name it keep it: change them in Schedules."
    }

    public static func deleteTitle(name: String) -> String { "Delete \(name)?" }

    public static func deleteMessage(threads: Int, schedules: Int) -> String {
        var parts: [String] = []
        if threads > 0 { parts.append(threads == 1 ? "1 thread loses it" : "\(threads) threads lose it") }
        if schedules > 0 { parts.append(schedules == 1 ? "1 schedule no longer names it" : "\(schedules) schedules no longer name it") }
        if parts.isEmpty { return "Its values are deleted from the vault." }
        return (parts + ["and its values are deleted from the vault."]).joined(separator: ", ")
    }

    public static func githubAccess(login: String) -> String { "\(login.isEmpty ? "GitHub" : login) · Repository access" }

    /// "just now", "5 min ago", "2 h ago" within a day, then "yesterday" or the date.
    static func ago(_ ms: Int64, now: Int64) -> String {
        let m = max(0, now - ms) / 60_000
        if m < 1 { return "just now" }
        if m < 60 { return "\(m) min ago" }
        if m < 24 * 60 { return "\(m / 60) h ago" }
        return lowerDay(Fmt.day(ms, now: now))
    }

    private static func lowerDay(_ d: String) -> String { d == "Today" || d == "Yesterday" ? d.lowercased() : d }

    private static func count(_ n: Int, _ noun: String) -> String? { n > 0 ? "\(n) \(noun)\(n == 1 ? "" : "s")" : nil }

    private static func line(_ parts: String...) -> String { parts.filter { !$0.isEmpty }.joined(separator: " · ") }
}
