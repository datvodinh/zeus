import Foundation

/// Words and times as the boards write them.
public enum Fmt {
    public static func clock(_ ms: Int64) -> String {
        guard ms > 0 else { return "" }
        let f = DateFormatter()
        f.timeStyle = .short
        f.dateStyle = .none
        return f.string(from: date(ms))
    }

    /// A time mark in a chat: the clock time today, with "Yesterday" or the day before it otherwise.
    public static func mark(_ ms: Int64, now: Date = Date()) -> String {
        guard ms > 0 else { return "" }
        let d = date(ms)
        let cal = Calendar.current
        if cal.isDate(d, inSameDayAs: now) { return clock(ms) }
        if let y = cal.date(byAdding: .day, value: -1, to: now), cal.isDate(d, inSameDayAs: y) { return "Yesterday \(clock(ms))" }
        return "\(d.formatted(.dateTime.day().month(.abbreviated))) \(clock(ms))"
    }

    public static func date(_ ms: Int64) -> Date { Date(timeIntervalSince1970: Double(ms) / 1000) }

    public static func nowMs() -> Int64 { Int64(Date().timeIntervalSince1970 * 1000) }

    public static func age(_ ms: Int64, now: Int64 = nowMs()) -> String {
        let s = max(0, (now - ms) / 1000)
        if s < 60 { return "now" }
        let m = Int((Double(s) / 60).rounded())
        if m < 60 { return "\(m)m" }
        let h = Int((Double(m) / 60).rounded())
        if h < 24 { return "\(h)h" }
        return "\(Int((Double(h) / 24).rounded()))d"
    }

    public static func dayTime(_ ms: Int64, now: Int64 = nowMs()) -> String {
        guard ms > 0 else { return "" }
        let cal = Calendar.current
        let d = date(ms)
        let n = date(now)
        let t = clock(ms)
        if cal.isDate(d, inSameDayAs: n) { return cal.component(.hour, from: d) >= 18 ? "Tonight \(t)" : "Today, \(t)" }
        if let tm = cal.date(byAdding: .day, value: 1, to: n), cal.isDate(d, inSameDayAs: tm) { return "Tomorrow \(t)" }
        if let y = cal.date(byAdding: .day, value: -1, to: n), cal.isDate(d, inSameDayAs: y) { return "Yesterday, \(t)" }
        let f = DateFormatter()
        f.setLocalizedDateFormatFromTemplate("MMM d")
        return "\(f.string(from: d)), \(t)"
    }

    /// A past day in a word: "Today", "Yesterday", or "Nov 20".
    public static func day(_ ms: Int64, now: Int64 = nowMs()) -> String {
        guard ms > 0 else { return "" }
        let cal = Calendar.current
        let d = date(ms)
        if cal.isDate(d, inSameDayAs: date(now)) { return "Today" }
        if let y = cal.date(byAdding: .day, value: -1, to: date(now)), cal.isDate(d, inSameDayAs: y) { return "Yesterday" }
        let f = DateFormatter()
        f.setLocalizedDateFormatFromTemplate("MMM d")
        return f.string(from: d)
    }

    /// A past moment as a short point in time: "14:02" today, "Nov 20" before.
    public static func since(_ ms: Int64, now: Int64 = nowMs()) -> String {
        guard ms > 0 else { return "" }
        if Calendar.current.isDate(date(ms), inSameDayAs: date(now)) { return clock(ms) }
        let f = DateFormatter()
        f.setLocalizedDateFormatFromTemplate("MMM d")
        return f.string(from: date(ms))
    }

    public static func minutesLeft(_ ms: Int64, now: Int64 = nowMs()) -> String {
        let m = max(0, Int((Double(ms - now) / 60000).rounded()))
        return m >= 60 ? "\(Int((Double(m) / 60).rounded())) h left" : "\(m) min left"
    }

    public static let envWord = ["dev": "Dev", "staging": "Staging", "prod": "Prod"]
    public static let envLong = ["dev": "Development", "staging": "Staging", "prod": "Production"]

    public static func env(_ e: String) -> String { envWord[e] ?? e }

    public static let harnessNames = [
        "claude-code": "Claude Code",
        "codex": "Codex",
        "opencode": "OpenCode",
        "computer-use": "Computer Use",
        "gemini-cli": "Gemini CLI",
        "grok-build": "Grok Build",
        "script": "Script"
    ]

    public static func harness(_ h: String) -> String { harnessNames[h] ?? h }

    /// Model names as the harnesses' CLIs list them (filled by `Client.models`); an id not listed yet shows as is.
    @MainActor public static var modelNames: [String: String] = [:]

    /// A model's name; empty is the harness's own default.
    @MainActor public static func model(_ m: String) -> String { m.isEmpty ? "Default" : modelNames[m] ?? m }

    public static func initials(_ name: String) -> String {
        let p = name.split(whereSeparator: \.isWhitespace).map(String.init)
        let a = p.first?.first.map(String.init) ?? ""
        let b: String
        if p.count > 1 { b = p[1].first.map(String.init) ?? "" } else { b = p.first.flatMap { $0.dropFirst().first }.map(String.init) ?? "" }
        return (a + b).uppercased()
    }

    public static func loginName(_ h: String) -> String {
        [
            "codex": "ChatGPT", "opencode": "ChatGPT in OpenCode", "claude-code": "Claude", "gemini-cli": "Google",
            "grok-build": "Grok"
        ][h] ?? harness(h)
    }
}
