import AppRules
import ClientKit
import CoreFFI

typealias Schedule = Protocol_V1_Schedule
typealias ScheduleRun = Protocol_V1_ScheduleRun

extension ScheduleRun {
    private static let words = [
        "queued": "Waiting for a machine", "running": "Working", "failed": "Failed", "missed": "Missed", "skipped": "Skipped", "canceled": "Stopped",
        "timed_out": "Took too long"
    ]

    var at: Int64 { forMs > 0 ? forMs : startedMs }
    var isBad: Bool { state == "failed" || state == "timed_out" }
    var isLive: Bool { state == "running" || state == "queued" }
    var lasted: Int64 { endedMs > 0 && startedMs > 0 ? max(0, endedMs - startedMs) : 0 }

    private var took: String { lasted >= 500 ? Fmt.took(lasted) : "" }

    var result: String {
        if state == "succeeded" { return took.isEmpty ? "Done" : took }
        let word = Self.words[state] ?? state
        return state == "failed" && exitCode != 0 ? "\(word), exit \(exitCode)" : word
    }

    var line: String {
        if state == "running", !machineName.isEmpty { return "Working on \(machineName)" }
        return state == "succeeded" && !took.isEmpty ? "Done in \(took)" : result
    }
}

extension Schedule {
    static let tells = [("always", "Every time"), ("on_failure", "If it fails"), ("never", "Never")]

    var waits: Bool { state == "pending_approval" }
    var isPaused: Bool { state == "paused" }
    var isScript: Bool { kind == "script" }

    var times: Rhythm.Times {
        get { Rhythm.Times(cron: cron, every: every, at: atMs) }
        set {
            cron = newValue.cron
            every = newValue.every
            atMs = newValue.at
        }
    }

    var repeats: String { Rhythm(times).words(label: label) }

    func next(now: Int64 = Fmt.nowMs()) -> String {
        if isPaused { return "Paused" }
        if waits { return "Needs you" }
        return nextRunMs > 0 ? Fmt.dayTime(nextRunMs, now: now) : "Never"
    }

    private var rank: Int64 { waits ? 0 : isPaused || nextRunMs == 0 ? .max : nextRunMs }

    func comes(before other: Schedule) -> Bool {
        rank == other.rank ? name.localizedCompare(other.name) == .orderedAscending : rank < other.rank
    }

    var inAgenda: AgendaDays.Item {
        AgendaDays.Item(
            id: id, name: name, state: state,
            runs: recent.map { AgendaDays.Ran(id: $0.id, state: $0.state, at: $0.at, started: $0.startedMs) },
            times: Array(Set(upcomingMs + [nextRunMs])).filter { $0 > 0 }.sorted(), steady: [.every, .hourly].contains(Rhythm(times).repeats))
    }
}

extension FleetView {
    func choices(with chosen: String) -> [(String, String)] {
        let names = machines.filter { $0.status == "approved" }.map(\.name)
        return [("", "Any machine")] + (names + (chosen.isEmpty || names.contains(chosen) ? [] : [chosen])).map { ($0, $0) }
    }
}
