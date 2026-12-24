import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AgendaScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let list = ScheduleStore.shared.list("")
        Loading(ready: list != nil, failed: client.loadFailure("the Agenda", loaded: list != nil, model: model, place: .rest)) {
            if let list, !list.isEmpty {
                TimelineView(.everyMinute) { _ in
                    let now = Fmt.nowMs()
                    if Kit.wide { AgendaTable(list: list, now: now) } else { AgendaList(list: list, now: now) }
                }
                .region("agenda")
            } else {
                empty
            }
        } skeleton: {
            ThreadBones()
        }
        .screen()
        .bar(BarName(name: "Agenda", plain: true)) {
            if list?.isEmpty == false { Text(Date.now, format: .dateTime.weekday(.wide).month(.wide).day()) }
        } buttons: {
            Button(action: add) { Image(systemName: "plus") }.accessibilityLabel("New Schedule").accessibilityIdentifier("new-schedule")
        }
        .tabPage()
        .modifier(LoadsSchedules())
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .onChange(of: list?.first.map { Route.schedule($0.project, $0.id) }, initial: true) { _, first in nav.offer(first, for: "agenda") }
    }

    private var empty: some View {
        let off = client.fleet().hostsOff
        return Nothing(
            off.isEmpty ? "Nothing is scheduled" : Fmt.offline(off), mood: off.isEmpty ? .ready : .sleep, item: off.isEmpty ? "mug" : nil,
            place: .rest
        ) {
            Button("New Schedule", action: add).buttonStyle(.main).accessibilityIdentifier("new-schedule-zero")
        }
    }

    private func add() { nav.newSchedule = ScheduleDraftIn(project: "") }
}

extension Nav {
    func open(_ slot: AgendaDays.Slot, of s: Schedule) {
        let run = s.recent.first { $0.id == slot.run }
        if let run, !run.thread.isEmpty, !s.isScript, !run.isBad { open(.thread(run.thread)) } else { open(.schedule(s.project, s.id)) }
    }
}
