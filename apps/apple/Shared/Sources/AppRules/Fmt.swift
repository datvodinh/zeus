import Foundation

public enum Fmt {
    public static func date(_ ms: Int64) -> Date { Date(timeIntervalSince1970: Double(ms) / 1000) }

    public static func nowMs() -> Int64 { Int64(Date().timeIntervalSince1970 * 1000) }

    public static func halves(_ locale: Locale = .current) -> Bool { [.oneToTwelve, .zeroToEleven].contains(locale.hourCycle) }

    public static func clock(_ ms: Int64, _ locale: Locale = .current) -> String {
        guard ms > 0 else { return "" }
        let at = Calendar.current.dateComponents([.hour, .minute], from: date(ms))
        return clock(hour: at.hour ?? 0, minute: at.minute ?? 0, locale)
    }

    public static func clock(hour: Int, minute: Int, _ locale: Locale = .current) -> String {
        let day = DateComponents(year: 2000, month: 1, day: 1, hour: hour, minute: minute)
        guard halves(locale), let at = Calendar.current.date(from: day) else { return "\(hour):\(minute < 10 ? "0" : "")\(minute)" }
        return at.formatted(Date.FormatStyle(date: .omitted, time: .shortened, locale: locale))
    }

    public static func clock(written words: Substring, _ locale: Locale = .current) -> String {
        let at = words.split(separator: ":").compactMap { Int($0) }
        return at.count == 2 ? clock(hour: at[0], minute: at[1], locale) : String(words)
    }

    public static func span(_ written: String, _ locale: Locale = .current) -> String {
        written.split(separator: "-").map { clock(written: $0, locale).replacing(/:00(?=\D)/, with: "") }.joined(separator: " to ")
    }

    public static func hourMark(_ hour: Int) -> Int { halves() ? (hour + 11) % 12 + 1 : hour }

    public static func age(_ ms: Int64, now: Int64 = nowMs()) -> String {
        let s = max(0, (now - ms) / 1000)
        if s < 60 { return "now" }
        let m = Int((Double(s) / 60).rounded())
        if m < 60 { return "\(m) min" }
        let h = Int((Double(m) / 60).rounded())
        if h < 24 { return "\(h) h" }
        return "\(Int((Double(h) / 24).rounded())) d"
    }

    public static func day(_ ms: Int64, now: Int64 = nowMs()) -> String {
        guard ms > 0 else { return "" }
        let calendar = Calendar.current
        let at = date(ms)
        let today = date(now)
        if calendar.isDate(at, inSameDayAs: today) { return "Today" }
        if let next = calendar.date(byAdding: .day, value: 1, to: today), calendar.isDate(at, inSameDayAs: next) { return "Tomorrow" }
        if let last = calendar.date(byAdding: .day, value: -1, to: today), calendar.isDate(at, inSameDayAs: last) { return "Yesterday" }
        if abs(at.timeIntervalSince(today)) < 6 * 86_400 { return at.formatted(.dateTime.weekday(.wide)) }
        return at.formatted(.dateTime.month(.abbreviated).day())
    }

    public static func dayTime(_ ms: Int64, now: Int64 = nowMs()) -> String { ms > 0 ? "\(day(ms, now: now)) \(clock(ms))" : "" }

    public static func mark(_ ms: Int64, now: Int64 = nowMs()) -> String {
        ms > 0 && Calendar.current.isDate(date(ms), inSameDayAs: date(now)) ? clock(ms) : dayTime(ms, now: now)
    }

    public static func when(_ ms: Int64, now: Int64 = nowMs()) -> String {
        guard ms > 0 else { return "" }
        let at = date(ms)
        if Calendar.current.isDate(at, inSameDayAs: date(now)) { return clock(ms) }
        if now - ms < 6 * 86_400_000 { return at.formatted(.dateTime.weekday(.abbreviated)) }
        return at.formatted(.dateTime.month(.abbreviated).day())
    }

    public static func done(_ ms: Int64, now: Int64 = nowMs()) -> String {
        guard ms > 0 else { return "Done" }
        let day = day(ms, now: now)
        return day == "Today" ? "Done at \(clock(ms))" : "Done \(midway(day))"
    }

    public static func took(_ ms: Int64) -> String {
        let s = max(1, Int((Double(ms) / 1000).rounded()))
        if s < 60 { return "\(s) s" }
        let m = Int((Double(s) / 60).rounded())
        if m < 60 { return "\(m) min" }
        return m.isMultiple(of: 60) ? "\(m / 60) h" : "\(m / 60) h \(m % 60) min"
    }

    public static func minutesLeft(_ ms: Int64, now: Int64 = nowMs()) -> String {
        let m = max(0, Int((Double(ms - now) / 60000).rounded()))
        return m >= 60 ? "\(Int((Double(m) / 60).rounded())) h left" : "\(m) min left"
    }

    public static func midway(_ when: String) -> String {
        for word in ["Today", "Tomorrow", "Yesterday"] where when.hasPrefix(word) { return word.lowercased() + when.dropFirst(word.count) }
        return when
    }

    /// What could not be done, with why: "Couldn't start the project: Mini is offline".
    public static func because(_ what: String, _ why: String) -> String { why.isEmpty ? what : "\(what): \(nice(why))" }

    public static func nice(_ words: String) -> String { words.replacingOccurrences(of: "'", with: "\u{2019}") }

    public static func system(_ os: String) -> String {
        ["darwin": "macOS", "macos": "macOS", "linux": "Linux", "windows": "Windows"][os] ?? os
    }

    public static func count(_ n: Int, _ one: String, _ many: String? = nil) -> String { "\(n) \(n == 1 ? one : many ?? one + "s")" }

    public static func share(_ on: Int, of all: Int) -> String { on == 0 ? "None" : on == all ? "All" : "\(on) of \(all)" }

    public static func listed(_ names: [String]) -> String {
        guard names.count > 1, let last = names.last else { return names.first ?? "" }
        return "\(names.dropLast().joined(separator: ", ")) and \(last)"
    }

    public static func offSince(_ ms: Int64, now: Int64 = nowMs()) -> String {
        ms > 0 ? "Offline since \(midway(mark(ms, now: now)))" : "Offline"
    }

    public static func offline(_ names: [String]) -> String { "\(listed(names)) \(names.count == 1 ? "is" : "are") offline" }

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

    @MainActor public static var modelNames: [String: String] = [:]

    @MainActor public static func model(_ m: String) -> String { m.isEmpty ? "Default" : modelNames[m] ?? m }

    public static func loginName(_ h: String) -> String {
        [
            "codex": "ChatGPT", "opencode": "ChatGPT in OpenCode", "claude-code": "Claude", "gemini-cli": "Google",
            "grok-build": "Grok"
        ][h] ?? harness(h)
    }
}
