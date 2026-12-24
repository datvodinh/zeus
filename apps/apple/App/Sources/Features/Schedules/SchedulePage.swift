import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct SchedulePage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    let id: String
    @State private var leaving: Schedule?
    @State private var editing = false
    private static let shown = 20

    var body: some View {
        let store = ScheduleStore.shared
        let s = store.schedule(id, in: project) ?? leaving
        Group {
            if let s {
                page(s)
            } else if store.list(project) != nil {
                Gone(what: .schedule).bar(BarName(name: "Schedule", plain: true))
            } else {
                Loading(ready: false) { EmptyView() } skeleton: { RowBones(groups: [1, 4, 1]) }.screen()
            }
        }
        .modifier(LoadsSchedules(project: project))
        .task(id: "\(id) \(s?.lastRunMs ?? 0) \(s?.lastState ?? "")") { await store.loadRuns(id, client) }
    }

    private func page(_ s: Schedule) -> some View {
        let runs = ScheduleStore.shared.history(of: s)
        let agenda = nav.tab == .agenda
        let name = model.project(project)?.name ?? ""
        return Page {
            RunHistory(runs: runs)
            ScheduleTimes(s: s)
            Text(verbatim: s.isScript ? s.run : s.goal)
                .words(s.isScript ? .code : .body)
                .foregroundStyle(Theme.text)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, Kit.now.rowSide)
                .padding(.vertical, Kit.pick(12, pad: 10, mac: 8))
                .card()
                .accessibilityIdentifier("schedule-words")
            Given(s: s)
            Rows { ForEach(runs.prefix(Self.shown), id: \.id) { row($0, s) } }.region("runs")
        }
        .bar(
            BarName(name: s.name, look: model.look(project), label: agenda ? "\(s.name), open \(name)" : s.name),
            action: agenda ? { nav.open(.chat(project)) } : nil
        ) {
            if agenda { Text(name) }
        } buttons: {
            more(s)
        }
        .foot {
            if s.waits {
                Button("Open Inbox") { nav.select(.inbox) }.buttonStyle(.main.wide).accessibilityIdentifier("review")
            } else {
                Button(s.isPaused ? "Resume" : "Run Now") { act(s, s.isPaused ? "resume" : "run_now") }
                    .buttonStyle(.main.wide)
                    .accessibilityIdentifier(s.isPaused ? "resume" : "run-now")
            }
        }
        .sheet(isPresented: $editing) { NewScheduleSheet(editing: s) }
        .region("schedule-detail")
    }

    private func row(_ run: ScheduleRun, _ s: Schedule) -> some View {
        Cell(Fmt.dayTime(run.at), action: { open(run, s) }) {
            Text(run.result).foregroundStyle(run.isBad ? Theme.danger : Theme.text2)
        }
        .monospacedDigit()
        .accessibilityIdentifier("run-row")
    }

    private func open(_ run: ScheduleRun, _ s: Schedule) {
        nav.open(!run.thread.isEmpty && !s.isScript ? .thread(run.thread) : .scheduleRun(project, id, run.id))
    }

    private func more(_ s: Schedule) -> some View {
        Menu {
            if !s.waits {
                if s.isPaused {
                    Button("Run Now") { act(s, "run_now") }.accessibilityIdentifier("run-once")
                } else {
                    Button("Pause") { act(s, "pause") }.accessibilityIdentifier("pause")
                }
            }
            Button("Edit") { editing = true }.accessibilityIdentifier("edit-schedule")
            Divider()
            Button("Delete", role: .destructive) {
                leaving = s
                nav.back()
                model.remove(s)
            }
            .accessibilityIdentifier("delete")
        } label: {
            Image(systemName: "ellipsis")
        }
        .menuIndicator(.hidden)
        .menuOrder(.fixed)
        .accessibilityLabel("More")
        .accessibilityIdentifier("schedule-more")
    }

    private func act(_ s: Schedule, _ action: String) {
        Task { if await model.act(on: s, action) { await ScheduleStore.shared.loadRuns(id, client) } }
    }
}

private struct ScheduleTimes: View {
    @Environment(AppModel.self) private var model
    let s: Schedule
    @State private var rhythm: Rhythm

    init(s: Schedule) {
        self.s = s
        _rhythm = State(initialValue: Rhythm(s.times))
    }

    private var changed: Bool { rhythm != Rhythm(s.times) && !rhythm.times.isEmpty }

    var body: some View {
        Rows {
            RhythmCells(rhythm: $rhythm, saves: true)
            Cell("Next") { Text(s.next()).monospacedDigit() }.accessibilityIdentifier("schedule-next")
            PickCell("Tell me", selection: tells, options: Schedule.tells, id: "schedule-tell")
        }
        .onChange(of: s.times) { _, now in if rhythm.times != now { rhythm = Rhythm(now) } }
        .task(id: rhythm) {
            guard changed else { return }
            try? await Task.sleep(for: .milliseconds(700))
            if !Task.isCancelled { save() }
        }
        .onDisappear { if changed { save() } }
    }

    private var tells: Binding<String> {
        Binding {
            Schedule.tells.contains { $0.0 == s.notify } ? s.notify : "never"
        } set: { next in
            ScheduleStore.shared.edit(s, model) { $0.notify = next }
        }
    }

    private func save() {
        let times = rhythm.times
        ScheduleStore.shared.edit(s, model) { $0.times = times }
    }
}

private struct Given: View {
    let s: Schedule

    var body: some View {
        Rows {
            ForEach(given, id: \.0) { Cell($0.0, value: $0.1) }
        }
        .region("schedule-grants")
    }

    private var given: [(String, String)] {
        [
            ("Runs on", s.machine),
            ("Stops after", s.timeoutS > 0 && s.timeoutS != 600 ? "\(Int((Double(s.timeoutS) / 60).rounded())) min" : ""),
            ("Connections", s.secrets.joined(separator: ", ")),
            ("Network", s.egress.joined(separator: ", ")),
            ("Commands", s.commands.joined(separator: ", "))
        ].filter { !$0.1.isEmpty }
    }
}
