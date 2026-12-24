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

    init(_ s: Schedule) {
        project = s.project
        words = s.isScript ? s.run : s.goal
        name = s.name
        kind = s.kind
        rhythm = Rhythm(s.times)
        machine = s.machine
        limit = s.timeoutS
        notify = s.notify
    }

    var said: String { words.trimmingCharacters(in: .whitespacesAndNewlines) }

    var called: String {
        let own = name.trimmingCharacters(in: .whitespacesAndNewlines)
        return own.isEmpty ? ScheduleName.from(words) : own
    }

    func filled(_ base: Schedule) -> Schedule {
        var s = base
        s.name = called
        s.project = project
        s.kind = kind
        s.run = kind == "script" ? said : ""
        s.goal = kind == "script" ? "" : said
        s.times = rhythm.times
        if s.tz.isEmpty { s.tz = TimeZone.current.identifier }
        s.machine = machine
        s.timeoutS = limit
        s.notify = notify
        return s
    }
}

struct NewScheduleSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    private let fixed: Bool
    private let editing: Schedule?
    private let saved: (Schedule) -> Void
    @State private var draft: Draft
    @State private var more: Bool
    @State private var busy = false
    @State private var failed = ""
    @FocusState private var typing: Bool
    private static let limits: [Int32] = [60, 300, 600, 1800, 3600]

    init(project: String = "", editing: Schedule? = nil, saved: @escaping (Schedule) -> Void = { _ in }) {
        fixed = !project.isEmpty || editing != nil
        self.editing = editing
        self.saved = saved
        _draft = State(initialValue: editing.map(Draft.init) ?? Draft(project: project))
        _more = State(initialValue: editing != nil)
    }

    var body: some View {
        let script = draft.kind == "script"
        SheetPage(editing == nil ? "New Schedule" : "Edit Schedule") {
            TextField(script ? "Script" : "What to do", text: $draft.words, prompt: prompt(script), axis: .vertical)
                .lineLimit(3...8)
                .font(.role(script ? .code : .body))
                .autocorrectionDisabled(script)
                .field(lines: true, high: Kit.pick(104, pad: 96, mac: 84))
                .focused($typing)
                .onTapGesture { typing = true }
                .accessibilityIdentifier("schedule-what")
            Rows {
                RhythmCells(rhythm: $draft.rhythm)
                if !fixed, model.projects.count > 1 {
                    PickCell("Project", selection: $draft.project, options: model.projects.map { ($0.id, $0.name) }, id: "schedule-project")
                }
                PickCell("Tell me", selection: $draft.notify, options: Schedule.tells, id: "schedule-tell")
                if !more {
                    Cell("More", chevron: true) { withAnimation(.settle) { more = true } }.accessibilityIdentifier("schedule-advanced")
                }
            }
            if more { rest(script) }
            if !failed.isEmpty {
                Text(failed).words(.sub).foregroundStyle(Theme.danger).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 4)
            }
        } foot: {
            Button(editing == nil ? "Add Schedule" : "Save") { Task { await save() } }
                .buttonStyle(.main.wide)
                .keyboardShortcut(.defaultAction)
                .disabled(busy || draft.said.isEmpty || draft.project.isEmpty || draft.rhythm.times.isEmpty)
                .accessibilityIdentifier("sheet-primary")
        }
        .region("new-schedule-sheet")
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .onAppear {
            if draft.project.isEmpty { draft.project = nav.lastProject ?? model.projects.first?.id ?? "" }
            if editing == nil { typing = true }
        }
    }

    private func prompt(_ script: Bool) -> Text {
        Text(script ? "mise run backup" : "What should it do?").foregroundStyle(Theme.text3)
    }

    private func rest(_ script: Bool) -> some View {
        Rows {
            InputRow(label: "Name", text: $draft.name, prompt: ScheduleName.from(draft.words).isEmpty ? "From the words" : ScheduleName.from(draft.words), id: "schedule-name")
            PickCell("Runs", selection: $draft.kind, options: [("agent", "An agent"), ("script", "A script")], id: "schedule-kind")
            PickCell("Runs on", selection: $draft.machine, options: machines, id: "schedule-machine")
            PickCell("Stops after", selection: $draft.limit, options: limits.map { ($0, "\($0 / 60) min") }, id: "schedule-limit")
        }
    }

    private var limits: [Int32] { Self.limits.contains(draft.limit) ? Self.limits : (Self.limits + [draft.limit]).sorted() }

    private var machines: [(String, String)] {
        let names = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        let kept = draft.machine.isEmpty || names.contains(draft.machine) ? [] : [draft.machine]
        return [("", "Any machine")] + (names + kept).map { ($0, $0) }
    }

    private func save() async {
        busy = true
        failed = ""
        defer { busy = false }
        let next = draft.filled(editing ?? Schedule())
        do {
            let made = try await client.call(.scheduleSet(.with { $0.schedule = next })) { if case .schedule(let x) = $0 { x } else { nil } }
            await ScheduleStore.shared.reload(client)
            model.show(made.waits ? "It waits for you in the Inbox" : editing == nil ? "\(made.name) is scheduled" : "Saved")
            dismiss()
            saved(made)
        } catch {
            failed = error.localizedDescription
        }
    }
}
