import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct RunPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    let schedule: String
    let run: String
    @State private var loaded = false

    var body: some View {
        let store = ScheduleStore.shared
        let s = store.schedule(schedule, in: project)
        let found = s.flatMap { s in store.history(of: s).first { $0.id == run } }
        Group {
            if let s, let found, loaded || !found.log.isEmpty {
                page(found, s)
            } else if loaded, store.list(project) != nil {
                Gone(what: .run).bar(BarName(name: "Run", plain: true))
            } else {
                Loading(ready: false) {
                    EmptyView()
                } skeleton: {
                    RowBones(groups: [2])
                }.screen()
            }
        }
        .modifier(LoadsSchedules(project: project))
        .task(id: "\(run) \(s?.lastState ?? "")") {
            await store.loadRuns(schedule, client)
            loaded = true
        }
    }

    private func page(_ r: ScheduleRun, _ s: Schedule) -> some View {
        Page {
            Text(r.line)
                .words(.sub)
                .foregroundStyle(r.isBad ? Theme.danger : Theme.text2)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, Kit.now.rowSide)
            Text(verbatim: r.log.trimmingCharacters(in: .newlines).isEmpty ? "It printed nothing." : r.log.trimmingCharacters(in: .newlines))
                .words(.code)
                .foregroundStyle(Theme.text)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, Kit.pick(15, pad: 15, mac: 14))
                .padding(.vertical, Kit.pick(11, pad: 11, mac: 8))
                .card(Kit.now.radius.inner)
                .accessibilityIdentifier("run-log")
        }
        .bar(BarName(name: Fmt.dayTime(r.at), plain: true)) { Text(s.name) }
        .foot {
            Button("Run Again") {
                Task { if await model.act(on: s, "run_now") { nav.back() } }
            }
            .buttonStyle(.main.wide)
            .accessibilityIdentifier("run-again")
        }
    }
}
