import AppRules
import DesignSystem
import SwiftUI

struct RhythmCells: View {
    @Binding var rhythm: Rhythm
    var saves = false

    var body: some View {
        PickCell("Repeat", selection: repeats, options: Repeat.allCases.map { ($0, $0.words) }, id: "schedule-when")
        if rhythm.repeats == .weekly {
            PickCell("Day", selection: $rhythm.day, options: Rhythm.days.enumerated().map { ($0.offset, $0.element) }, id: "schedule-day")
        }
        if rhythm.takesTime { TimeCell(label: "At", hour: $rhythm.hour, minute: $rhythm.minute, id: "schedule-time") }
        if rhythm.repeats == .every {
            PickCell("Every", selection: $rhythm.every, options: spans.map { ($0, Rhythm.span($0)) }, id: "schedule-every")
        }
        if rhythm.repeats == .cron {
            if saves {
                SavedRow(label: "Cron", value: rhythm.cron, needed: true, id: "schedule-cron") { rhythm.cron = $0 }
            } else {
                InputRow(label: "Cron", text: $rhythm.cron, mono: true, id: "schedule-cron")
            }
        }
        if rhythm.repeats == .once {
            DateCell(label: "On", value: Fmt.dayTime(rhythm.at), date: once, from: .now, parts: [.date, .hourAndMinute], id: "schedule-once")
        }
    }

    private var spans: [String] { Rhythm.spans.contains(rhythm.every) ? Rhythm.spans : [rhythm.every] + Rhythm.spans }

    private var repeats: Binding<Repeat> {
        Binding {
            rhythm.repeats
        } set: { next in
            withAnimation(.settle) {
                if next == .once, rhythm.at < Fmt.nowMs() { rhythm.at = Fmt.nowMs() + 3_600_000 }
                rhythm.repeats = next
            }
        }
    }

    private var once: Binding<Date> {
        Binding(get: { Fmt.date(rhythm.at) }, set: { rhythm.at = Int64($0.timeIntervalSince1970 * 1000) })
    }
}
