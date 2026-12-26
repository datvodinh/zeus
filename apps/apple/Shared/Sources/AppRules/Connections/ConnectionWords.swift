import Foundation

public enum ConnectionWords {
    public static let badKey = "A name is capitals, digits and _, like STRIPE_API_KEY."
    public static let keeps = "A thread asks you the first time it needs it, and keeps it until it is done."

    public static func allowed(threads: Int, schedules: Int) -> String {
        let parts = [threads > 0 ? Fmt.count(threads, "thread") : "", schedules > 0 ? Fmt.count(schedules, "schedule") : ""]
        return parts.contains { !$0.isEmpty } ? parts.filter { !$0.isEmpty }.joined(separator: ", ") : "Nowhere yet"
    }

    public static func firstLine(_ description: String) -> String {
        description.split(whereSeparator: \.isNewline).map { $0.trimmingCharacters(in: .whitespaces) }.first { !$0.isEmpty } ?? ""
    }

    public static func thread(project: String, sinceMs: Int64, running: Bool, now: Int64 = Fmt.nowMs()) -> String {
        let age = Fmt.age(sinceMs, now: now)
        return line(project, running ? "in use" : age == "now" ? "allowed now" : "allowed \(age) ago")
    }

    public static func schedule(project: String) -> String { line(project, "schedule") }

    public static func take(_ name: String, from thread: String) -> (ask: String, words: String) {
        ("Take \(name) from \u{201C}\(thread)\u{201D}?", "Its run stops. The thread asks you again the next time it needs \(name).")
    }

    public static func takeAll(_ name: String, threads: Int, schedules: Int) -> (ask: String, words: String) {
        let lose = threads == 1 ? "1 thread loses it and asks again." : "\(threads) threads lose it and ask again."
        return ("Take \(name) from every thread?", schedules > 0 ? "\(lose) Schedules keep it." : lose)
    }

    private static func line(_ project: String, _ rest: String) -> String { project.isEmpty ? rest : "\(project), \(rest)" }
}
