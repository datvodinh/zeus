import ClientKit
import SwiftUI

typealias Schedule = Protocol_V1_Schedule
typealias ScheduleRun = Protocol_V1_ScheduleRun

private let notifyWord = ["always": "Always", "on_failure": "On failure", "never": "Never", "digest": "Digest"]

extension ScheduleRun {
    var duration: String {
        let ms = endedMs - startedMs
        guard endedMs > 0, ms > 0 else { return "" }
        let s = Int((Double(ms) / 1000).rounded())
        return s < 60 ? "\(s)s" : "\(Int((Double(s) / 60).rounded())) min"
    }

    var result: String {
        let st = ["succeeded": "Succeeded", "failed": "Failed", "running": "Running", "missed": "Missed", "skipped": "Skipped",
                  "canceled": "Canceled", "timed_out": "Timed out", "queued": "Queued"][state] ?? state
        let extra = state == "failed" || state == "timed_out" ? "exit \(exitCode)" : duration
        return [st, extra].filter { !$0.isEmpty }.joined(separator: " · ")
    }

    var when: String { Fmt.dayTime(forMs > 0 ? forMs : startedMs) }
}

extension Schedule {
    var lastWord: String {
        if state == "paused" { return "Paused" }
        if state == "pending_approval" { return "Waiting for approval" }
        return ["succeeded": "Succeeded", "failed": "Failed", "running": "Running", "missed": "Missed"][lastState] ?? ""
    }

    var nextWord: String { state == "active" && nextRunMs > 0 ? Fmt.dayTime(nextRunMs) : label }
}

@MainActor
func loadSchedules(_ client: Client, _ project: String) async -> [Schedule]? {
    (try? await client.call(.scheduleList(.with { $0.project = project }), { if case .schedules(let x) = $0 { x } else { nil } }))?.schedules
}

@MainActor
func loadRuns(_ client: Client, _ id: String) async -> [ScheduleRun] {
    let h: Protocol_V1_ScheduleHistory? = try? await client.call(.scheduleRuns(.with { $0.id = id })) { r -> Protocol_V1_ScheduleHistory? in
        if case .scheduleHistory(let x) = r { x } else { nil }
    }
    let runs: [ScheduleRun] = h?.runs ?? []
    return runs.sorted { $0.forMs > $1.forMs }
}

/// A project's schedules: on/off, next run and last result; a list beside the detail on wide screens.
struct SchedulesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var list: [Schedule] = []
    @State private var query = ""
    @State private var add = false
    @State private var selection: String?

    var body: some View {
        let rev = client.rev(Streams.schedules(project))
        let items = list.filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
        let wide = !nav.compact
        HStack(spacing: 0) {
            List(selection: wide ? $selection : .constant(nil)) {
                Sec {
                    ForEach(items, id: \.id) { s in
                        row(s).tag(s.id)
                    }
                }
            }
            .boardForm()
            .accessibilityIdentifier("schedule-list")
            .frame(maxWidth: wide ? 340 : .infinity)
            if wide {
                if let s = items.first(where: { $0.id == selection }) ?? items.first {
                    ScheduleDetail(s: s, project: project) { await reload() }
                        .frame(maxWidth: .infinity)
                } else {
                    EmptyState(title: "No schedules").frame(maxWidth: .infinity)
                }
            }
        }
        .overlay { if items.isEmpty, !wide { EmptyState(title: "No schedules") } }
        .background(Theme.bg.ignoresSafeArea())
        .projectTabs(project, .schedules, title: "Schedules")
        .largeTitle()
        .searchable(text: $query)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button { add = true } label: { Label("New Schedule", systemImage: "plus") }
                    .accessibilityIdentifier("new-schedule")
            }
        }
        .sheet(isPresented: $add) {
            NewScheduleSheet(project: project) { s in
                add = false
                Task {
                    await reload()
                    if wide { selection = s.id } else { nav.open(.schedule(project, s.id)) }
                }
            }
        }
        .task(id: "schedules:\(project)") { await client.watching([Streams.schedules(project)]) }
        .task(id: "\(project):\(rev)") { await reload() }
    }

    private func row(_ s: Schedule) -> some View {
        HStack {
            VStack(alignment: .leading, spacing: 2) {
                Text(s.name).font(Theme.F.body).lineLimit(1)
                Text([s.nextWord, s.lastWord].filter { !$0.isEmpty }.joined(separator: " · "))
                    .font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
            }
            .padding(.vertical, Theme.mac ? 4 : 6)
            .contentShape(Rectangle())
            .onTapGesture { if nav.compact { nav.open(.schedule(project, s.id)) } else { selection = s.id } }
            Spacer()
            if s.state != "pending_approval" {
                Toggle("", isOn: Binding(get: { s.state == "active" }, set: { on in
                    Task { await act(s.id, on ? "resume" : "pause") }
                }))
                .labelsHidden()
                .accessibilityLabel(s.name)
            }
        }
        .accessibilityIdentifier("schedule-row")
    }

    private func reload() async {
        if let l = await loadSchedules(client, project) { list = l }
    }

    private func act(_ id: String, _ action: String) async {
        if await model.run(.scheduleAct(.with { $0.id = id; $0.action = action })) != nil { await reload() }
    }
}

struct ScheduleDetailScreen: View {
    @Environment(Client.self) private var client
    let project: String
    let id: String
    @State private var list: [Schedule]?

    var body: some View {
        let rev = client.rev(Streams.schedules(project))
        Group {
            if let s = list?.first(where: { $0.id == id }) {
                ScheduleDetail(s: s, project: project) { await reload() }.navigationTitle(s.name)
            } else if list != nil {
                EmptyState(title: "")
            } else {
                ProgressView()
            }
        }
        .task(id: "schedules:\(project)") { await client.watching([Streams.schedules(project)]) }
        .task(id: "\(id):\(rev)") { await reload() }
    }

    private func reload() async { list = await loadSchedules(client, project) ?? list }
}

/// A schedule: what it runs, its grant and policy, its last runs, and Pause, Run Now, Delete.
struct ScheduleDetail: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let s: Schedule
    let project: String
    let changed: () async -> Void
    @State private var runs: [ScheduleRun] = []
    @State private var confirm = false

    var body: some View {
        Form {
            Section {
                VStack(alignment: .leading, spacing: 14) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(s.name).font(Theme.mac ? Theme.F.title2 : Theme.F.title1)
                        Text(s.label).font(Theme.F.callout).foregroundStyle(Theme.text2)
                    }
                    HStack(spacing: 10) {
                        if s.state != "pending_approval" {
                            Button("Run Now") {
                                Task {
                                    await act("run_now")
                                    runs = await loadRuns(client, s.id)
                                }
                            }
                            .buttonStyle(PillButtonStyle(primary: true, large: true))
                            .accessibilityIdentifier("run-now")
                        }
                        if s.state == "active" {
                            Button("Pause") { Task { await act("pause") } }.buttonStyle(.pillLarge).accessibilityIdentifier("pause")
                        }
                        if s.state == "paused" {
                            Button("Resume") { Task { await act("resume") } }.buttonStyle(.pillLarge).accessibilityIdentifier("resume")
                        }
                    }
                    .controlSize(.small)
                }
                .listRowBackground(Color.clear)
                .listRowInsets(EdgeInsets(top: 0, leading: 4, bottom: 0, trailing: 4))
            }
            Sec("Action") {
                if s.kind == "script" {
                    LabeledContent("Script") { Text(s.run).font(Theme.F.monoBody) }
                } else {
                    LabeledContent("Goal", value: s.goal)
                }
                LabeledContent("Timeout", value: "\(Int((Double(s.timeoutS) / 60).rounded())) min")
                LabeledContent("Runs On", value: s.machine.isEmpty ? "Any machine" : s.machine)
                LabeledContent("Environment", value: Fmt.env(s.env))
            }
            Sec("Grant and Policy") {
                LabeledContent("Secrets", value: s.secrets.isEmpty ? "None" : s.secrets.joined(separator: ", "))
                LabeledContent("Network", value: s.egress.isEmpty ? "None" : s.egress.joined(separator: ", "))
                LabeledContent("Commands", value: s.commands.isEmpty
                    ? (s.kind == "script" ? String(s.run.split(whereSeparator: \.isWhitespace).first ?? "") : "Agent")
                    : s.commands.joined(separator: ", "))
                LabeledContent("Notify", value: notifyWord[s.notify] ?? s.notify)
            }
            if !runs.isEmpty {
                Sec("Runs") {
                    ForEach(runs.prefix(20), id: \.id) { r in
                        Button {
                            if !r.thread.isEmpty, s.kind == "agent" { nav.open(.thread(r.thread)) } else { nav.open(.scheduleRun(project, s.id, r.id)) }
                        } label: {
                            LabeledContent(r.when, value: r.result)
                        }
                        .foregroundStyle(Theme.text)
                        .accessibilityIdentifier("run-row")
                    }
                }
                .region("runs")
            }
            Sec {
                Button("Delete Schedule", role: .destructive) { confirm = true }
                    .accessibilityIdentifier("delete")
            }
        }
        .boardForm()
        .region("schedule-detail")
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

    private func act(_ action: String) async {
        if await model.run(.scheduleAct(.with { $0.id = s.id; $0.action = action })) != nil { await changed() }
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
                            .font(.system(size: 12.5, design: .monospaced))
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
                                if await model.run(.scheduleAct(.with { $0.id = schedule; $0.action = "run_now" })) != nil { nav.back() }
                            }
                        }
                        .accessibilityIdentifier("run-again")
                    }
                }
            } else if runs != nil {
                EmptyState(title: "")
            } else {
                ProgressView()
            }
        }
        .task { runs = await loadRuns(client, schedule) }
    }
}

/// New Schedule: name, script or agent goal, when, environment, machine, timeout and notify.
struct NewScheduleSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: String
    let saved: (Schedule) -> Void
    @State private var name = ""
    @State private var kind = "script"
    @State private var what = ""
    @State private var when = "daily"
    @State private var time = Calendar.current.date(bySettingHour: 8, minute: 0, second: 0, of: .now) ?? .now
    @State private var day = 1
    @State private var every = "15m"
    @State private var cron = "0 8 * * *"
    @State private var env = "dev"
    @State private var machine = ""
    @State private var timeout: Int32 = 600
    @State private var notify = "on_failure"
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        NavigationStack {
            Form {
                Sec {
                    TextField("Name", text: $name).accessibilityIdentifier("schedule-name")
                    Picker("Runs", selection: $kind) {
                        Text("Script").tag("script")
                        Text("Agent").tag("agent")
                    }
                    .pickerStyle(.segmented)
                    TextField(kind == "script" ? "Script" : "Goal", text: $what)
                        .font(kind == "script" ? .system(.body, design: .monospaced) : .body)
                        .autocorrectionDisabled(kind == "script")
                        .accessibilityIdentifier("schedule-what")
                }
                Sec {
                    Picker("When", selection: $when) {
                        Text("Every day").tag("daily")
                        Text("Weekdays").tag("weekdays")
                        Text("Every week").tag("weekly")
                        Text("Repeating").tag("every")
                        Text("Cron").tag("cron")
                    }
                    .accessibilityIdentifier("schedule-when")
                    if when == "weekly" {
                        Picker("Day", selection: $day) {
                            ForEach(0..<7, id: \.self) { Text(Calendar.current.weekdaySymbols[$0]).tag($0) }
                        }
                    }
                    if ["daily", "weekdays", "weekly"].contains(when) {
                        DatePicker("Time", selection: $time, displayedComponents: .hourAndMinute)
                    }
                    if when == "every" {
                        Picker("Every", selection: $every) {
                            ForEach(["5m", "15m", "30m", "1h", "6h", "12h"], id: \.self) {
                                Text($0.replacingOccurrences(of: "m", with: " min").replacingOccurrences(of: "h", with: " h")).tag($0)
                            }
                        }
                    }
                    if when == "cron" {
                        TextField("Cron", text: $cron).font(Theme.F.monoBody).autocorrectionDisabled()
                    }
                }
                Sec {
                    Picker("Environment", selection: $env) {
                        Text("Dev").tag("dev")
                        Text("Staging").tag("staging")
                        Text("Prod").tag("prod")
                    }
                    .accessibilityIdentifier("schedule-env")
                    Picker("Runs On", selection: $machine) {
                        Text("Any machine").tag("")
                        ForEach(machines, id: \.self) { Text($0).tag($0) }
                    }
                    Picker("Timeout", selection: $timeout) {
                        ForEach([Int32(60), 300, 600, 1800, 3600], id: \.self) { Text("\($0 / 60) min").tag($0) }
                    }
                    Picker("Notify", selection: $notify) {
                        ForEach(["always", "on_failure", "never", "digest"], id: \.self) { Text(notifyWord[$0] ?? $0).tag($0) }
                    }
                }
                if !err.isEmpty { Sec { Text(err).foregroundStyle(Theme.danger) } }
            }
            .boardForm()
            .region("new-schedule-sheet")
            .navigationTitle("New Schedule")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Save Schedule") { Task { await save() } }
                        .disabled(busy || name.trimmingCharacters(in: .whitespaces).isEmpty || what.trimmingCharacters(in: .whitespaces).isEmpty)
                        .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .sheetSize(520, 540)
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private var cronOf: String {
        let c = Calendar.current.dateComponents([.hour, .minute], from: time)
        let h = c.hour ?? 8
        let m = c.minute ?? 0
        switch when {
        case "daily": return "\(m) \(h) * * *"
        case "weekdays": return "\(m) \(h) * * 1-5"
        case "weekly": return "\(m) \(h) * * \(day)"
        case "cron": return cron.trimmingCharacters(in: .whitespaces)
        default: return ""
        }
    }

    private func save() async {
        busy = true
        err = ""
        defer { busy = false }
        let w = what.trimmingCharacters(in: .whitespaces)
        let s = Schedule.with {
            $0.name = name.trimmingCharacters(in: .whitespaces)
            $0.project = project
            $0.kind = kind
            $0.run = kind == "script" ? w : ""
            $0.goal = kind == "agent" ? w : ""
            $0.cron = when == "every" ? "" : cronOf
            $0.every = when == "every" ? every : ""
            $0.tz = TimeZone.current.identifier
            $0.env = env
            $0.machine = machine
            $0.timeoutS = timeout
            $0.notify = notify
        }
        do {
            let sc = try await client.call(.scheduleSet(.with { $0.schedule = s }), { if case .schedule(let x) = $0 { x } else { nil } })
            model.show(sc.state == "pending_approval" ? "Waiting for approval in the Inbox" : "Schedule saved")
            saved(sc)
        } catch {
            err = error.localizedDescription
        }
    }
}
