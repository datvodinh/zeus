import Foundation

public enum Repeat: String, CaseIterable, Sendable {
    case hourly, daily, weekdays, weekly, every, cron, once

    public var words: String {
        switch self {
        case .hourly: "Every hour"
        case .daily: "Every day"
        case .weekdays: "Weekdays"
        case .weekly: "Every week"
        case .every: "More often"
        case .cron: "Custom (cron)"
        case .once: "Once"
        }
    }
}

public struct Rhythm: Equatable, Sendable {
    public struct Times: Equatable, Sendable {
        public var cron = ""
        public var every = ""
        public var at: Int64 = 0

        public init(cron: String = "", every: String = "", at: Int64 = 0) {
            self.cron = cron
            self.every = every
            self.at = at
        }

        public var isEmpty: Bool { cron.isEmpty && every.isEmpty && at == 0 }
    }

    public static let days = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"]
    public static let spans = ["5m", "15m", "30m", "1h", "2h", "6h", "12h"]

    public var repeats = Repeat.daily
    public var hour = 8
    public var minute = 0
    public var day = 1
    public var every = "15m"
    public var cron = "0 8 * * *"
    public var at: Int64 = 0

    public init() {}

    public init(_ times: Times) {
        if times.at > 0 {
            repeats = .once
            at = times.at
        } else if !times.every.isEmpty {
            repeats = .every
            every = times.every
        } else {
            repeats = .cron
            cron = times.cron
            read(times.cron.split(whereSeparator: \.isWhitespace).map(String.init))
        }
    }

    private mutating func read(_ parts: [String]) {
        guard parts.count == 5, let m = Self.number(parts[0]), parts[2] == "*", parts[3] == "*" else { return }
        if parts[1] == "*" {
            guard parts[4] == "*" else { return }
            repeats = .hourly
            minute = m
            return
        }
        guard let h = Self.number(parts[1]) else { return }
        switch parts[4] {
        case "*": repeats = .daily
        case "1-5": repeats = .weekdays
        default:
            guard let d = Self.number(parts[4]), d <= 7 else { return }
            repeats = .weekly
            day = d % 7
        }
        hour = h
        minute = m
    }

    private static func number(_ s: String) -> Int? { s.allSatisfy(\.isNumber) ? Int(s) : nil }

    public var takesTime: Bool { [.daily, .weekdays, .weekly].contains(repeats) }

    public var times: Times {
        switch repeats {
        case .once: Times(at: at)
        case .every: Times(every: every)
        case .cron: Times(cron: cron.trimmingCharacters(in: .whitespaces))
        case .hourly: Times(cron: "\(minute) * * * *")
        case .daily: Times(cron: "\(minute) \(hour) * * *")
        case .weekdays: Times(cron: "\(minute) \(hour) * * 1-5")
        case .weekly: Times(cron: "\(minute) \(hour) * * \(day)")
        }
    }

    public func words(label: String = "") -> String {
        switch repeats {
        case .hourly, .daily, .weekdays, .once: repeats.words
        case .weekly: "Every \(Self.days.indices.contains(day) ? Self.days[day] : "week")"
        case .every: "Every \(Self.span(every))"
        case .cron: label.isEmpty ? cron : label
        }
    }

    public static func span(_ every: String) -> String {
        guard let m = every.prefixMatch(of: /(?:(\d+)h)?(?:(\d+)m)?/) else { return every }
        let hours = m.output.1.flatMap { Int($0) } ?? 0
        let minutes = m.output.2.flatMap { Int($0) } ?? 0
        if hours == 1, minutes == 0 { return "hour" }
        let words = [hours > 0 ? Fmt.count(hours, "hour") : "", minutes > 0 ? "\(minutes) min" : ""].filter { !$0.isEmpty }
        return words.isEmpty ? every : words.joined(separator: " ")
    }
}
