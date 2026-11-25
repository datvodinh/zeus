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
        .inlineTitle()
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
                ScheduleDetail(s: s, project: project) { await reload() }.navigationTitle(s.name).inlineTitle()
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
                if Theme.mac || !nav.compact {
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
                NavigationLink {
                    advanced.navigationTitle("Advanced")
                } label: {
                    Cell("Advanced", chevron: true) { EmptyView() }
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("advanced")
            }
            Group2 {
                Button { confirm = true } label: {
                    Text("Delete Schedule")
                        .font(Theme.F.body)
                        .foregroundStyle(Theme.danger)
                        .frame(maxWidth: .infinity)
                        .frame(minHeight: 52)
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
            ToolbarSpacer(.fixed, placement: .primaryAction)
            ToolbarItem(placement: .primaryAction) {
                Menu {
                    Button("Run Now", systemImage: "play") { Task { await runNow() } }
                    Button("Delete Schedule", systemImage: "trash", role: .destructive) { confirm = true }
                } label: {
                    Image(systemName: "ellipsis")
                }
                .accessibilityLabel("More")
                .accessibilityIdentifier("schedule-more")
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
        if s.state == "paused" { return ["Paused", model.project(s.project)?.name ?? ""].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ") }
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
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 10)
            .frame(minHeight: 52)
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
                LabeledContent("Environment", value: Fmt.env(s.env))
            }
            Sec("Grant and Policy") {
                LabeledContent("Secrets", value: s.secrets.isEmpty ? "None" : s.secrets.joined(separator: ", "))
                LabeledContent("Network", value: s.egress.isEmpty ? "None" : s.egress.joined(separator: ", "))
                LabeledContent("Commands", value: s.commands.isEmpty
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
        if await model.run(.scheduleAct(.with { $0.id = s.id; $0.action = action })) != nil { await changed() }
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
                    Cell(r.when, action: {
                        if !r.thread.isEmpty, s.kind == "agent" { nav.open(.thread(r.thread)) } else { nav.open(.scheduleRun(project, s.id, r.id)) }
                    }) { Text(r.result) }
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

/// New Schedule: one big field for what should happen, the repeat chips (Hourly, Every day, Weekdays, Weekly, Once),
/// then Time, Project and Notify, and Advanced (name, script or agent, environment, machine, timeout, cron). Opened
/// with a schedule, it edits that one.
struct NewScheduleSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @Environment(Nav.self) private var nav
    let project: String
    var editing: Schedule?
    let saved: (Schedule) -> Void
    @State private var chosen = ""
    @State private var name = ""
    @State private var kind = "agent"
    @State private var what = ""
    @State private var when = "daily"
    @State private var time = Calendar.current.date(bySettingHour: 8, minute: 0, second: 0, of: .now) ?? .now
    @State private var once = Date.now.addingTimeInterval(3600)
    @State private var day = 1
    @State private var every = "1h"
    @State private var cron = "0 8 * * *"
    @State private var env = "dev"
    @State private var machine = ""
    @State private var timeout: Int32 = 600
    @State private var notify = "on_failure"
    @State private var err = ""
    @State private var busy = false
    @FocusState private var focused: Bool

    private static let repeats = [("hourly", "Hourly"), ("daily", "Every day"), ("weekdays", "Weekdays"), ("weekly", "Weekly"),
                                  ("once", "Once")]

    var body: some View {
        let projects = model.projects
        NavigationStack {
            Page(spacing: 22) {
                TextField(kind == "script" ? "The script to run" : "What should happen, in your words", text: $what, axis: .vertical)
                    .font(kind == "script" ? Theme.mono(17) : Theme.F.chat)
                    .lineLimit(3...8)
                    .autocorrectionDisabled(kind == "script")
                    .focused($focused)
                    .padding(16)
                    .frame(minHeight: 120, alignment: .topLeading)
                    .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg3))
                    .accessibilityIdentifier("schedule-what")
                WrapChips {
                    ForEach(Self.repeats, id: \.0) { k, label in
                        Chip(title: label, primary: when == k) { withAnimation(.snappy) { when = k } }
                            .accessibilityIdentifier("repeat-\(k)")
                    }
                }
                Group2 {
                    if when == "once" {
                        DatePicker("Time", selection: $once, in: Date.now..., displayedComponents: [.date, .hourAndMinute])
                            .font(Theme.F.body)
                            .padding(.horizontal, Theme.S.cell)
                            .frame(minHeight: 52)
                    } else if when == "hourly" {
                        PickCell(label: "Every", selection: $every, options: ["15m", "30m", "1h", "2h", "6h", "12h"].map {
                            ($0, $0.replacingOccurrences(of: "m", with: " min").replacingOccurrences(of: "h", with: " h"))
                        })
                    } else if when != "cron" {
                        DatePicker("Time", selection: $time, displayedComponents: .hourAndMinute)
                            .font(Theme.F.body)
                            .padding(.horizontal, Theme.S.cell)
                            .frame(minHeight: 52)
                        if when == "weekly" {
                            Sep()
                            PickCell(label: "Day", selection: $day, options: (0..<7).map { ($0, Calendar.current.weekdaySymbols[$0]) })
                        }
                    }
                    if editing == nil {
                        if when != "cron" { Sep() }
                        PickCell(label: "Project", selection: $chosen, options: projects.map { ($0.id, $0.name) }, id: "schedule-project")
                    }
                    Sep()
                    PickCell(label: "Notify", selection: $notify, options: ["always", "on_failure", "never", "digest"].map { ($0, notifyWord[$0] ?? $0) })
                    Sep()
                    NavigationLink { advanced } label: { Cell("Advanced", chevron: true) { EmptyView() } }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("schedule-advanced")
                }
                if !err.isEmpty { Text(err).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 4) }
            }
            .region("new-schedule-sheet")
            .navigationTitle(editing == nil ? "New Schedule" : "Edit Schedule")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button { dismiss() } label: { Image(systemName: "xmark") }.accessibilityLabel("Cancel")
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(editing == nil ? "Create" : "Save") { Task { await save() } }
                        .disabled(busy || chosen.isEmpty || what.trimmingCharacters(in: .whitespaces).isEmpty)
                        .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.large])
        .presentationCornerRadius(Theme.R.sheet)
        .sheetStyle()
        .sheetSize(520, 540)
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .onAppear {
            chosen = project.isEmpty ? (nav.lastProject ?? projects.first?.id ?? "") : project
            if let e = editing { fill(e) } else { focused = true }
        }
    }

    private var advanced: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        return Form {
            Sec {
                TextField("Name", text: $name, prompt: Text(autoName.isEmpty ? "Name" : autoName)).accessibilityIdentifier("schedule-name")
                Picker("Runs", selection: $kind) {
                    Text("Agent").tag("agent")
                    Text("Script").tag("script")
                }
                .pickerStyle(.segmented)
                .accessibilityIdentifier("schedule-kind")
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
            }
            Sec("Custom repeat") {
                Toggle("Cron", isOn: Binding(get: { when == "cron" }, set: { when = $0 ? "cron" : "daily" }))
                if when == "cron" {
                    TextField("Cron", text: $cron).font(Theme.F.monoBody).autocorrectionDisabled()
                }
            }
        }
        .boardForm()
        .navigationTitle("Advanced")
    }

    private var autoName: String {
        let w = what.trimmingCharacters(in: .whitespacesAndNewlines).replacingOccurrences(of: "\n", with: " ")
        guard w.count > 40 else { return w }
        let cut = w.prefix(40)
        return String(cut[..<(cut.lastIndex(of: " ") ?? cut.endIndex)])
    }

    private func fill(_ e: Schedule) {
        name = e.name
        kind = e.kind
        what = e.kind == "script" ? e.run : e.goal
        env = e.env
        machine = e.machine
        timeout = e.timeoutS
        notify = e.notify
        if !e.every.isEmpty {
            when = "hourly"
            every = e.every
        } else if e.atMs > 0 {
            when = "once"
            once = Fmt.date(e.atMs)
        } else {
            let f = e.cron.split(separator: " ").map(String.init)
            if f.count == 5, let m = Int(f[0]), let h = Int(f[1]) {
                time = Calendar.current.date(bySettingHour: h, minute: m, second: 0, of: .now) ?? time
                if f[4] == "*" { when = "daily" } else if f[4] == "1-5" { when = "weekdays" } else if let d = Int(f[4]) { when = "weekly"; day = d } else { when = "cron" }
                if f[2] != "*" || f[3] != "*" { when = "cron" }
            } else {
                when = "cron"
            }
            cron = e.cron
        }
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
        let w = what.trimmingCharacters(in: .whitespacesAndNewlines)
        let n = name.trimmingCharacters(in: .whitespaces)
        var s = editing ?? Schedule()
        s.name = n.isEmpty ? autoName : n
        s.project = editing?.project ?? chosen
        s.kind = kind
        s.run = kind == "script" ? w : ""
        s.goal = kind == "agent" ? w : ""
        s.cron = when == "hourly" || when == "once" ? "" : cronOf
        s.every = when == "hourly" ? every : ""
        s.atMs = when == "once" ? Int64(once.timeIntervalSince1970 * 1000) : 0
        if s.tz.isEmpty { s.tz = TimeZone.current.identifier }
        s.env = env
        s.machine = machine
        s.timeoutS = timeout
        s.notify = notify
        do {
            let sc = try await client.call(.scheduleSet(.with { $0.schedule = s }), { if case .schedule(let x) = $0 { x } else { nil } })
            model.show(sc.state == "pending_approval" ? "Waiting for approval in the Inbox" : editing == nil ? "Schedule created" : "Schedule saved")
            saved(sc)
        } catch {
            err = error.localizedDescription
        }
    }
}
