import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct NewThreadSheet: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let from: String
    @State private var goal = ""
    @State private var named: String?
    @State private var machine = ""
    @State private var failed = ""
    @State private var busy = false
    @FocusState private var focused: Bool

    private static let longest = 60

    static func title(_ goal: String) -> String {
        let words = goal.trimmingCharacters(in: .whitespacesAndNewlines)
        return String((words.split { $0 == "." || $0 == "\n" }.first ?? "").prefix(longest))
    }

    private var title: Binding<String> { Binding(get: { named ?? Self.title(goal) }, set: { named = $0 }) }

    var body: some View {
        SheetPage("New Thread") {
            TextField("What should it do?", text: $goal, prompt: Text("What should it do?").foregroundStyle(Theme.text3), axis: .vertical)
                .lineLimit(4...8)
                .focused($focused)
                .field(lines: true)
                .accessibilityIdentifier("new-thread-goal")
            Rows {
                InputRow(label: "Title", text: title, prompt: "From the words", id: "new-thread-title")
                PickCell(
                    "Runs on", selection: $machine, options: [("", FleetView.anyMachine)] + client.fleet().workers.map { ($0, $0) }, id: "new-thread-runs-on")
            }
            if !failed.isEmpty { Note(failed).foregroundStyle(Theme.danger) }
        } foot: {
            Button("Start") { Task { await start() } }
                .buttonStyle(.main.wide)
                .disabled(goal.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || busy)
                .accessibilityIdentifier("sheet-primary")
        }
        .region("new-thread-sheet")
        .onAppear { focused = true }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func start() async {
        busy = true
        failed = ""
        defer { busy = false }
        do {
            let made = try await client.call(
                .threadSpawn(
                    .with {
                        $0.fromThread = from
                        $0.goal = goal.trimmingCharacters(in: .whitespacesAndNewlines)
                        $0.title = title.wrappedValue.trimmingCharacters(in: .whitespacesAndNewlines)
                        if !machine.isEmpty { $0.needs.prefer = [machine] }
                    }), { if case .threadDetail(let d) = $0 { d } else { nil } })
            dismiss()
            nav.open(.thread(made.thread.id))
        } catch {
            failed = error.localizedDescription
        }
    }
}
