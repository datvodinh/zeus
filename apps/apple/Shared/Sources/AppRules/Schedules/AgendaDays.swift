import Foundation

public struct AgendaDays: Equatable, Sendable {
    public struct Ran: Equatable, Sendable {
        public let id: String
        public let state: String
        public let at: Int64
        public let started: Int64

        public init(id: String, state: String, at: Int64, started: Int64 = 0) {
            self.id = id
            self.state = state
            self.at = at
            self.started = started
        }

        public var isBad: Bool { state == "failed" || state == "timed_out" }
        public var isLive: Bool { state == "running" || state == "queued" }
    }

    public struct Item: Equatable, Sendable {
        public let id: String
        public let name: String
        public let state: String
        public let runs: [Ran]
        public let times: [Int64]
        public let steady: Bool

        public init(id: String, name: String, state: String, runs: [Ran] = [], times: [Int64] = [], steady: Bool = false) {
            self.id = id
            self.name = name
            self.state = state
            self.runs = runs
            self.times = times
            self.steady = steady
        }
    }

    public struct Slot: Equatable, Sendable, Identifiable {
        public let id: String
        public let ms: Int64
        public let item: String
        public var run: String?
        let name: String
    }

    public struct Day: Equatable, Sendable, Identifiable {
        public let id: String
        public var slots: [Slot]
    }

    public enum Line: Equatable, Sendable, Identifiable {
        case day(String)
        case slot(Slot)
        case now

        public var id: String {
            switch self {
            case .day(let words): "day \(words)"
            case .slot(let slot): slot.id
            case .now: "now"
            }
        }
    }

    private static let day: Int64 = 86_400_000

    public let waits: [Slot]
    public let past: [Slot]
    public let next: [Slot]
    public let later: [Day]

    public init(_ items: [Item], now: Int64) {
        waits = items.filter { $0.state == "pending_approval" }.map { Slot(id: "w:\($0.id)", ms: 0, item: $0.id, name: $0.name) }
        past = items.compactMap { Self.past(of: $0, now) }.sorted(by: Self.before)
        let due = items.filter { $0.state == "active" }.flatMap { Self.firsts(of: $0, now) }.sorted(by: Self.before)
        next = due.filter { Self.same($0.ms, now) }
        var days: [Day] = []
        for slot in due where !Self.same(slot.ms, now) {
            let head = Self.head(slot.ms, now)
            if days.last?.id == head { days[days.count - 1].slots.append(slot) } else { days.append(Day(id: head, slots: [slot])) }
        }
        later = days
    }

    /// The days as one list of lines, for one `ForEach` (`ThreadGroup.lines`): what was tomorrow's is the same row today.
    public var lines: [Line] {
        let soon = later.flatMap { [.day($0.id)] + $0.slots.map(Line.slot) }
        let idle = waits.isEmpty ? [] : [.day("Not started")] + waits.map(Line.slot)
        return [.day("Today")] + past.map(Line.slot) + [.now] + next.map(Line.slot) + soon + idle
    }

    private static func before(_ a: Slot, _ b: Slot) -> Bool { a.ms == b.ms ? a.name.localizedCompare(b.name) == .orderedAscending : a.ms < b.ms }

    private static func same(_ a: Int64, _ b: Int64) -> Bool { Calendar.current.isDate(Fmt.date(a), inSameDayAs: Fmt.date(b)) }

    private static func head(_ ms: Int64, _ now: Int64) -> String {
        if same(ms, now + day) { return "Tomorrow" }
        let at = Fmt.date(ms)
        if ms - now < 6 * day { return at.formatted(.dateTime.weekday(.wide)) }
        return at.formatted(.dateTime.weekday(.wide).month(.wide).day())
    }

    private static func past(of item: Item, _ now: Int64) -> Slot? {
        guard let run = item.runs.first(where: { $0.isLive || ($0.at <= now && (same($0.at, now) || $0.isBad)) }) else { return nil }
        if !run.isLive, now - run.at > day { return nil }
        if run != item.runs.first, run.isBad, !same(run.at, now) { return nil }
        let ms = run.isLive && run.started > 0 ? run.started : run.at
        return Slot(id: "r:\(run.id)", ms: ms, item: item.id, run: run.id, name: item.name)
    }

    private static func firsts(of item: Item, _ now: Int64) -> [Slot] {
        let times = Set(item.times.filter { $0 > now }).sorted()
        return times.enumerated()
            .filter { i, ms in i == 0 || !same(ms, times[i - 1]) }
            .map { Slot(id: "n:\(item.id):\($0.element)", ms: $0.element, item: item.id, name: item.name) }
    }
}

public struct DayMark: Equatable, Sendable {
    public enum Kind: Sendable { case done, bad, next, later }

    public let at: Double
    public let kind: Kind

    private static let most = 48

    public static func part(_ ms: Int64) -> Double {
        let start = dayStart(ms)
        return Double(ms - start) / Double(dayStart(start + 30 * 3_600_000) - start)
    }

    private static func dayStart(_ ms: Int64) -> Int64 {
        Int64(Calendar.current.startOfDay(for: Fmt.date(ms)).timeIntervalSince1970 * 1000)
    }

    public static func marks(_ item: AgendaDays.Item, now: Int64) -> [Self] {
        let start = dayStart(now)
        let end = dayStart(start + 30 * 3_600_000)
        let at = { (ms: Int64) in Double(ms - start) / Double(end - start) }
        let ran = item.runs.filter { !$0.isLive && $0.at >= start && $0.at <= now }.map { Self(at: at($0.at), kind: $0.isBad ? .bad : .done) }
        guard item.state == "active" else { return ran }
        let due = coming(item, now, end).enumerated().map { Self(at: at($0.element), kind: $0.offset == 0 ? .next : .later) }
        return ran + due
    }

    private static func coming(_ item: AgendaDays.Item, _ now: Int64, _ end: Int64) -> [Int64] {
        var times = item.times.filter { $0 > now }
        if item.steady, times.count > 1, let last = times.last {
            let step = times[1] - times[0]
            var next = last + step
            while step > 0, next < end, times.count < most {
                times.append(next)
                next += step
            }
        }
        return times.filter { $0 < end }
    }
}
