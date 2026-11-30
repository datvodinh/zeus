import ClientKit
import DesignSystem
import SwiftUI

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

    private static let repeats = [
        ("hourly", "Hourly"), ("daily", "Every day"), ("weekdays", "Weekdays"), ("weekly", "Weekly"),
        ("once", "Once")
    ]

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
                            .frame(minHeight: Theme.S.cellHeight)
                    } else if when == "hourly" {
                        PickCell(
                            label: "Every", selection: $every,
                            options: ["15m", "30m", "1h", "2h", "6h", "12h"].map {
                                ($0, $0.replacingOccurrences(of: "m", with: " min").replacingOccurrences(of: "h", with: " h"))
                            })
                    } else if when != "cron" {
                        DatePicker("Time", selection: $time, displayedComponents: .hourAndMinute)
                            .font(Theme.F.body)
                            .padding(.horizontal, Theme.S.cell)
                            .frame(minHeight: Theme.S.cellHeight)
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
                    NavigationLink {
                        advanced
                    } label: {
                        Cell("Advanced", chevron: true) { EmptyView() }
                    }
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
                    Button {
                        dismiss()
                    } label: {
                        Image(systemName: "xmark")
                    }.accessibilityLabel("Cancel")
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
                if f[4] == "*" {
                    when = "daily"
                } else if f[4] == "1-5" {
                    when = "weekdays"
                } else if let d = Int(f[4]) {
                    when = "weekly"
                    day = d
                } else {
                    when = "cron"
                }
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
