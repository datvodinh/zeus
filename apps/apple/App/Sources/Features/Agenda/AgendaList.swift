import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct AgendaList: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let list: [Schedule]
    let now: Int64

    var body: some View {
        let days = AgendaDays(list.map(\.inAgenda), now: now)
        let byID = Dictionary(list.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
        Listed {
            DayHead(words: "Today", first: true)
            slots(days.past, byID)
            NowLine(now: now)
            slots(days.next, byID)
            ForEach(days.later) { day in
                DayHead(words: day.id)
                slots(day.slots, byID)
            }
            if !days.waits.isEmpty {
                DayHead(words: "Not started")
                slots(days.waits, byID)
            }
        }
        .animation(.settle, value: days)
        .refreshable { await ScheduleStore.shared.load("", client) }
    }

    private func slots(_ slots: [AgendaDays.Slot], _ byID: [String: Schedule]) -> some View {
        ForEach(slots) { slot in if let s = byID[slot.item] { row(slot, s) } }
    }

    private func row(_ slot: AgendaDays.Slot, _ s: Schedule) -> some View {
        let run = s.recent.first { $0.id == slot.run }
        let live = run?.isLive == true
        let bad = run?.isBad == true
        return SlotRow(
            time: s.waits ? "" : Fmt.clock(slot.ms), name: s.name, line: run?.line ?? (s.waits ? "Waits for you in the Inbox" : s.repeats),
            dim: run != nil && !bad && !live, red: bad, id: "agenda-row"
        ) {
            nav.open(slot, of: s)
        } aside: {
            Face(model.look(s.project), mood: live ? .work : nil, size: 34)
        }
        .contextMenu { ScheduleMenu(model: model, s: s) }
    }
}

private struct DayHead: View {
    let words: String
    var first = false

    var body: some View {
        Text(words)
            .words(.name)
            .foregroundStyle(Theme.text)
            .padding(.horizontal, 16)
            .padding(.top, first ? 0 : 22)
            .padding(.bottom, 4)
            .accessibilityAddTraits(.isHeader)
            .accessibilityIdentifier("agenda-day")
    }
}

private struct NowLine: View {
    let now: Int64

    var body: some View {
        HStack(spacing: 0) {
            Text(Fmt.clock(now))
                .words(.small, .semibold)
                .monospacedDigit()
                .foregroundStyle(Theme.text)
                .frame(width: CGFloat(74).grown, alignment: .leading)
            Capsule().fill(Theme.text).frame(height: 1.5)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 4)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("agenda-now")
    }
}
