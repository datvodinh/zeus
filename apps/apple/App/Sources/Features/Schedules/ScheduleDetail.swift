import ClientKit
import DesignSystem
import SwiftUI

struct ScheduleDetailScreen: View {
    @Environment(Client.self) private var client
    let project: String
    let id: String
    @State private var list: [Schedule]?

    var body: some View {
        let rev = client.rev(Streams.schedules(project))
        Group {
            if let s = list?.first(where: { $0.id == id }) {
                ScheduleDetail(s: s, project: project) { await reload() }.navigationTitle(s.name).inlineTitle()
            } else if list != nil {
                EmptyState(title: "")
            } else {
                Dots()
            }
        }
        .task(id: "schedules:\(project)") { await client.watching([Streams.schedules(project)]) }
        .task(id: "\(id):\(rev)") { await reload() }
    }

    private func reload() async { list = await loadSchedules(client, project) ?? list }
}

/// A schedule: its state, Run Now and Pause (Resume and Run Once when paused), the last 14 runs as bars, the last
/// runs with All Runs, the task (what, repeat, notify, advanced) and Delete Schedule. Edit sits in the bar.
struct ScheduleDetail: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let s: Schedule
    let project: String
    let changed: () async -> Void
    @State private var runs: [ScheduleRun] = []
    @State private var confirm = false
    @State private var edit = false

    var body: some View {
        let history = runs.isEmpty ? s.recent : runs
        Page(spacing: 22) {
            VStack(alignment: .leading, spacing: 4) {
                if Theme.mac {
                    Text(s.name).font(Theme.F.title2)
                }
                StatusWords(mark, Theme.timed(words, 14))
            }
            .padding(.horizontal, 4)
            if s.state == "pending_approval" {
                Button("Review in Inbox") { nav.select(.inbox) }
                    .buttonStyle(.pillPrimaryLarge)
                    .accessibilityIdentifier("review")
            } else {
                GlassEffectContainer {
                    HStack(spacing: 10) {
                        if s.state == "paused" {
                            Button("Resume") { Task { await act("resume") } }
                                .buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("resume")
                            Button("Run Once") { Task { await runNow() } }
                                .buttonStyle(.pillLarge).accessibilityIdentifier("run-now")
                        } else {
                            Button("Run Now") { Task { await runNow() } }
                                .buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("run-now")
                            Button("Pause") { Task { await act("pause") } }
                                .buttonStyle(.pillLarge).accessibilityIdentifier("pause")
                        }
                    }
                }
            }
            if !history.isEmpty {
                VStack(alignment: .leading, spacing: 0) {
                    Header(text: "Last 14 runs")
                    RunHistory(runs: history)
                }
                Group2(head: "Runs") {
                    ForEach(Array(history.prefix(5).enumerated()), id: \.element.id) { i, r in
                        if i > 0 { Sep() }
                        runRow(r)
                    }
                    if history.count > 5 {
                        Sep()
                        NavigationLink {
                            AllRuns(s: s, project: project, runs: history)
                        } label: {
                            Cell("All Runs", chevron: true) { Text("\(history.count)") }
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("all-runs")
                    }
                }
                .region("runs")
            }
            Group2(head: "Task") {
                if s.kind == "script" {
                    Cell("Script") { Text(s.run).font(Theme.mono(15)) }
                } else {
                    Cell("Goal") { Text(s.goal) }
                }
                Sep()
                Cell("Repeat") { Theme.timed(s.label, 17) }
                Sep()
                Cell("Notify", value: notifyWord[s.notify] ?? s.notify)
                Sep()
                Cell("Connections", value: s.secrets.isEmpty ? "None" : s.secrets.joined(separator: ", "))
                Sep()
                NavigationLink {
                    advanced.navigationTitle("Advanced")
                } label: {
                    Cell("Advanced", chevron: true) { EmptyView() }
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("advanced")
            }
            Group2 {
                Button {
                    confirm = true
                } label: {
                    Text("Delete Schedule")
                        .font(Theme.F.body)
                        .foregroundStyle(Theme.danger)
                        .frame(maxWidth: .infinity)
                        .frame(minHeight: Theme.S.cellHeight)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("delete")
            }
        }
        .region("schedule-detail")
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button("Edit") { edit = true }.accessibilityIdentifier("edit-schedule")
            }
        }
        .sheet(isPresented: $edit) {
            NewScheduleSheet(project: s.project, editing: s) { _ in
                edit = false
                Task { await changed() }
            }
        }
        .confirmationDialog("Delete \(s.name)?", isPresented: $confirm) {
            Button("Delete \(s.name)", role: .destructive) {
                Task {
                    await act("delete")
                    nav.back()
                }
            }
            .accessibilityIdentifier("delete-confirm")
        }
        .task(id: "\(s.id):\(s.lastRunMs):\(s.lastState)") { runs = await loadRuns(client, s.id) }
    }

    private var mark: Mark {
        s.state == "paused" ? .paused : s.state == "pending_approval" ? .needsYou : s.lastState == "failed" ? .failed : .scheduled
    }

    private var words: String {
        if s.state == "paused" { return [s.pausedWords, model.project(s.project)?.name ?? ""].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ") }
        if s.state == "pending_approval" { return "Waiting for your approval" }
        let next = s.nextRunMs > 0 ? "Next run \(Fmt.dayTime(s.nextRunMs))" : s.label
        return s.lastState == "failed" ? "Last run failed \u{00B7} \(next)" : next
    }

    private func runRow(_ r: ScheduleRun) -> some View {
        let failed = r.state == "failed" || r.state == "timed_out"
        return Button {
            if !r.thread.isEmpty, s.kind == "agent" { nav.open(.thread(r.thread)) } else { nav.open(.scheduleRun(project, s.id, r.id)) }
        } label: {
            HStack(spacing: 10) {
                Text(r.when).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 8)
                StatusWords(failed ? .failed : r.state == "running" ? .running : r.state == "succeeded" ? .done : .none, r.result)
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 10)
            .frame(minHeight: Theme.S.cellHeight)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("run-row")
    }

    private var advanced: some View {
        Form {
            Sec("Placement") {
                LabeledContent("Timeout", value: "\(Int((Double(s.timeoutS) / 60).rounded())) min")
                LabeledContent("Runs On", value: s.machine.isEmpty ? "Any machine" : s.machine)
            }
            Sec("Grant and Policy") {
                LabeledContent("Secrets", value: s.secrets.isEmpty ? "None" : s.secrets.joined(separator: ", "))
                LabeledContent("Network", value: s.egress.isEmpty ? "None" : s.egress.joined(separator: ", "))
                LabeledContent(
                    "Commands",
                    value: s.commands.isEmpty
                        ? (s.kind == "script" ? String(s.run.split(whereSeparator: \.isWhitespace).first ?? "") : "Agent")
                        : s.commands.joined(separator: ", "))
            }
        }
        .boardForm()
    }

    private func runNow() async {
        await act("run_now")
        runs = await loadRuns(client, s.id)
    }

    private func act(_ action: String) async {
        if await model.run(
            .scheduleAct(
                .with {
                    $0.id = s.id
                    $0.action = action
                })) != nil
        {
            await changed()
        }
    }
}

/// Every run of a schedule, newest first.
struct AllRuns: View {
    @Environment(Nav.self) private var nav
    let s: Schedule
    let project: String
    let runs: [ScheduleRun]

    var body: some View {
        Page {
            Group2 {
                ForEach(Array(runs.enumerated()), id: \.element.id) { i, r in
                    if i > 0 { Sep() }
                    Cell(
                        r.when,
                        action: {
                            if !r.thread.isEmpty, s.kind == "agent" { nav.open(.thread(r.thread)) } else { nav.open(.scheduleRun(project, s.id, r.id)) }
                        }
                    ) { Text(r.result) }
                    .accessibilityIdentifier("run-row")
                }
            }
        }
        .navigationTitle("All Runs")
        .inlineTitle()
    }
}

/// One run's log, with Run Again.
struct ScheduleRunScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    let schedule: String
    let run: String
    @State private var runs: [ScheduleRun]?

    var body: some View {
        Group {
            if let r = runs?.first(where: { $0.id == run }) {
                ScrollView {
                    VStack(alignment: .leading, spacing: 12) {
                        Text(r.result).font(Theme.F.sub).foregroundStyle(r.state == "failed" || r.state == "timed_out" ? Theme.danger : Theme.text2)
                        Text(r.log.isEmpty ? " " : r.log)
                            .font(.scaled(size: 12.5, design: .monospaced))
                            .lineSpacing(5)
                            .foregroundStyle(Theme.text2)
                            .textSelection(.enabled)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.horizontal, 14)
                            .padding(.vertical, 12)
                            .background(RoundedRectangle(cornerRadius: Theme.R.tool, style: .continuous).fill(Theme.code))
                            .accessibilityIdentifier("run-log")
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.vertical, 8)
                    .frame(maxWidth: 720)
                    .frame(maxWidth: .infinity)
                }
                .screen()
                .navigationTitle(r.when)
                .toolbar {
                    ToolbarItem(placement: .primaryAction) {
                        Button("Run Again") {
                            Task {
                                if await model.run(
                                    .scheduleAct(
                                        .with {
                                            $0.id = schedule
                                            $0.action = "run_now"
                                        })) != nil
                                {
                                    nav.back()
                                }
                            }
                        }
                        .accessibilityIdentifier("run-again")
                    }
                }
            } else if runs != nil {
                EmptyState(title: "")
            } else {
                Dots()
            }
        }
        .task { runs = await loadRuns(client, schedule) }
    }
}
