import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// New Thread from a thread's menu: a goal, a title filled from it, and where it runs. The new thread is an ordinary
/// thread with this one's goal and latest summary as context; Start opens it.
struct NewThreadSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let from: String
    @State private var goal = ""
    @State private var title = ""
    @State private var titleEdited = false
    @State private var runsOn = ""
    @State private var busy = false
    @FocusState private var focused: Bool

    var body: some View {
        let computers = client.fleet().machines.filter { $0.status == "approved" && $0.role == "computer" }.map(\.name)
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    TextField("What should it do?", text: $goal, axis: .vertical)
                        .font(Theme.F.chat)
                        .lineLimit(3...8)
                        .focused($focused)
                        .padding(16)
                        .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(Theme.bg3))
                        .accessibilityIdentifier("new-thread-goal")
                    Group2 {
                        Cell("Title") {
                            TextField(
                                "",
                                text: Binding(
                                    get: { title },
                                    set: {
                                        title = $0
                                        titleEdited = true
                                    })
                            )
                            .multilineTextAlignment(.trailing)
                            .accessibilityIdentifier("new-thread-title")
                        }
                        Sep()
                        PickCell(
                            label: "Runs on", selection: $runsOn,
                            options: [("", "Coordinator picks")] + computers.map { ($0, $0) }, id: "new-thread-runs-on")
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 8)
            }
            .scrollContentBackground(.hidden)
            .background(Theme.bg2.ignoresSafeArea())
            .navigationTitle("New Thread")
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
                    Button("Start") { Task { await start() } }
                        .disabled(goal.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || busy)
                        .accessibilityIdentifier("new-thread-start")
                }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .onAppear { focused = true }
        .onChange(of: goal) { _, g in if !titleEdited { title = Self.title(g) } }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    /// The goal's first sentence, cut to 60 characters, as the broker would name it.
    static func title(_ goal: String) -> String {
        let g = goal.trimmingCharacters(in: .whitespacesAndNewlines)
        let first = g.split(whereSeparator: { $0 == "." || $0 == "\n" }).first.map(String.init) ?? g
        return String(first.prefix(60))
    }

    private func start() async {
        busy = true
        defer { busy = false }
        let r = await model.run(
            .threadSpawn(
                .with {
                    $0.fromThread = from
                    $0.goal = goal.trimmingCharacters(in: .whitespacesAndNewlines)
                    $0.title = title.trimmingCharacters(in: .whitespacesAndNewlines)
                    if !runsOn.isEmpty { $0.needs = .with { $0.prefer = [runsOn] } }
                }))
        guard case .threadDetail(let d)? = r?.result else { return }
        model.haptic(.send)
        dismiss()
        nav.open(.thread(d.thread.id))
    }
}
