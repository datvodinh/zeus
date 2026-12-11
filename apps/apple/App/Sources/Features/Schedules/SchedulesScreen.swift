import ClientKit
import DesignSystem
import SwiftUI

typealias Schedule = Protocol_V1_Schedule

typealias ScheduleRun = Protocol_V1_ScheduleRun

let notifyWord = ["always": "Always", "on_failure": "On failure", "never": "Never", "digest": "Digest"]

extension ScheduleRun {
    var duration: String {
        let ms = endedMs - startedMs
        guard endedMs > 0, ms > 0 else { return "" }
        let s = Int((Double(ms) / 1000).rounded())
        return s < 60 ? "\(s)s" : "\(Int((Double(s) / 60).rounded())) min"
    }

    var result: String {
        let st =
            [
                "succeeded": "Succeeded", "failed": "Failed", "running": "Running", "missed": "Missed", "skipped": "Skipped",
                "canceled": "Canceled", "timed_out": "Timed out", "queued": "Queued"
            ][state] ?? state
        let extra = state == "failed" || state == "timed_out" ? "exit \(exitCode)" : duration
        return [st, extra].filter { !$0.isEmpty }.joined(separator: " · ")
    }

    var when: String { Fmt.dayTime(forMs > 0 ? forMs : startedMs) }
}

extension Schedule {
    var lastWord: String {
        if state == "paused" { return pausedWords }
        if state == "pending_approval" { return "Waiting for approval" }
        return ["succeeded": "Succeeded", "failed": "Failed", "running": "Running", "missed": "Missed"][lastState] ?? ""
    }

    var pausedWords: String { pausedMs > 0 ? "Paused since \(Fmt.since(pausedMs))" : "Paused" }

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

/// A project's schedules: on/off, next run and last result. A row pushes its detail.
struct SchedulesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var list: [Schedule] = []
    @State private var query = ""
    @State private var add = false

    var body: some View {
        let rev = client.rev(Streams.schedules(project))
        let items = list.filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
        List {
            Sec {
                ForEach(items, id: \.id) { s in
                    row(s).tag(s.id)
                }
            }
        }
        .boardForm()
        .accessibilityIdentifier("schedule-list")
        .frame(maxWidth: .infinity)
        .overlay { if items.isEmpty { EmptyState(title: "No schedules") } }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle("Schedules")
        .inlineTitle()
        .searchable(text: $query)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    add = true
                } label: {
                    Label("New Schedule", systemImage: "plus")
                }
                .accessibilityIdentifier("new-schedule")
            }
        }
        .sheet(isPresented: $add) {
            NewScheduleSheet(project: project) { s in
                add = false
                Task {
                    await reload()
                    nav.open(.schedule(project, s.id))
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
            .onTapGesture { nav.open(.schedule(project, s.id)) }
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(.isButton)
            Spacer()
            if s.state != "pending_approval" {
                Toggle(
                    "",
                    isOn: Binding(
                        get: { s.state == "active" },
                        set: { on in
                            Task { await act(s.id, on ? "resume" : "pause") }
                        })
                )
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
        if await model.run(
            .scheduleAct(
                .with {
                    $0.id = id
                    $0.action = action
                })) != nil
        {
            await reload()
        }
    }
}
