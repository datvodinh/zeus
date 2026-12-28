import AppRules
import ClientKit
import DesignSystem
import SwiftUI

private struct Draft: Equatable {
    var project = ""
    var words = ""
    var name = ""
    var kind = "agent"
    var rhythm = Rhythm()
    var machine = ""
    var limit: Int32 = 600
    var notify = "on_failure"

    init(project: String) {
        self.project = project
    }

    var said: String { words.trimmingCharacters(in: .whitespacesAndNewlines) }

    var called: String {
        let own = name.trimmingCharacters(in: .whitespacesAndNewlines)
        return own.isEmpty ? ScheduleName.from(words) : own
    }

    var schedule: Schedule {
        .with {
            $0.name = called
            $0.project = project
            $0.kind = kind
            $0.run = kind == "script" ? said : ""
            $0.goal = kind == "script" ? "" : said
            $0.times = rhythm.times
            $0.tz = TimeZone.current.identifier
            $0.machine = machine
            $0.timeoutS = limit
            $0.notify = notify
        }
    }
}

struct NewScheduleSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    private let fixed: Bool
    private let saved: (Schedule) -> Void
    @State private var draft: Draft
    @State private var more = false
    @State private var busy = false
    @State private var failed = ""
    @FocusState private var typing: Bool
    private static let limits: [Int32] = [60, 300, 600, 1800, 3600]

    init(project: String = "", saved: @escaping (Schedule) -> Void = { _ in }) {
        fixed = !project.isEmpty
        self.saved = saved
        _draft = State(initialValue: Draft(project: project))
    }

    var body: some View {
        let script = draft.kind == "script"
        SheetPage("New Schedule") {
            TextField(script ? "Script" : "What to do", text: $draft.words, prompt: prompt(script), axis: .vertical)
                .lineLimit(3...8)
                .font(.role(script ? .code : .body))
                .autocorrectionDisabled(script)
                .field(lines: true, high: Kit.pick(104, pad: 96, mac: 84))
                .focused($typing)
                .tapTypes($typing)
                .accessibilityIdentifier("schedule-what")
            Rows {
                RhythmCells(rhythm: $draft.rhythm)
                if !fixed, model.projects.count > 1 {
                    PickCell("Project", selection: $draft.project, options: model.projects.map { ($0.id, $0.name) }, id: "schedule-project")
                }
                PickCell("Notify me", selection: $draft.notify, options: Schedule.tells, id: "schedule-tell")
                if !more {
                    Cell("More", chevron: true) { withAnimation(.settle) { more = true } }.accessibilityIdentifier("schedule-advanced")
                }
            }
            if more { rest(script) }
            if !failed.isEmpty {
                Text(failed).words(.sub).foregroundStyle(Theme.danger).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 4)
            }
        } foot: {
            Button("Add Schedule") { Task { await save() } }
                .buttonStyle(.main.wide)
                .keyboardShortcut(.defaultAction)
                .disabled(busy || draft.said.isEmpty || draft.project.isEmpty || draft.rhythm.times.isEmpty)
                .accessibilityIdentifier("sheet-primary")
        }
        .region("new-schedule-sheet")
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .onAppear {
            if draft.project.isEmpty { draft.project = nav.lastProject ?? model.projects.first?.id ?? "" }
            typing = true
        }
    }

    private func prompt(_ script: Bool) -> Text {
        Text(script ? "mise run backup" : "What should it do?").foregroundStyle(Theme.text3)
    }

    private func rest(_ script: Bool) -> some View {
        Rows {
            InputRow(label: "Name", text: $draft.name, prompt: ScheduleName.from(draft.words).isEmpty ? "Optional" : ScheduleName.from(draft.words), id: "schedule-name")
            PickCell("Done by", selection: $draft.kind, options: [("agent", "An agent"), ("script", "A script")], id: "schedule-kind")
            PickCell("Machine", selection: $draft.machine, options: client.fleet().choices(with: draft.machine), id: "schedule-machine")
            PickCell("Time limit", selection: $draft.limit, options: Self.limits.map { ($0, "\($0 / 60) min") }, id: "schedule-limit")
        }
    }

    private func save() async {
        busy = true
        failed = ""
        defer { busy = false }
        do {
            let made = try await client.call(.scheduleSet(.with { $0.schedule = draft.schedule })) { if case .schedule(let x) = $0 { x } else { nil } }
            await ScheduleStore.shared.reload(client)
            model.show(made.waits ? "It needs you, in the Inbox" : "\(made.name) is scheduled")
            dismiss()
            saved(made)
        } catch {
            failed = error.localizedDescription
        }
    }
}
