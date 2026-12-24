import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct DetailRows: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let tv: ThreadView
    @State private var choosing = false

    var body: some View {
        if let t = tv.thread {
            let last = tv.runs.last
            let pick = ModelPick.of(t, model)
            if let screen = tv.screen, screen.live || client.lastFrame(screen.run) != nil {
                ScreenView(run: screen.run, on: screen.live, radius: Kit.now.radius.card)
            }
            Rows {
                Cell("Machine", value: last?.machineName ?? "None yet", chevron: last != nil, action: last.map { run in { open(.machine(run.machine)) } })
                if let moved = tv.moved { Cell("Moved from \(moved.from) to \(moved.to)").accessibilityIdentifier("moved") }
                agent(t, pick)
                ThreadModel(t: t, model: t.model.isEmpty ? last?.model ?? "" : t.model, picks: pick != nil)
                if let branch = tv.branch { Cell("Branch", value: branch, mono: true).accessibilityIdentifier("thread-branch") }
                Cell("Started", value: Fmt.dayTime(t.createdMs))
            }
            Rows {
                PickCell(
                    "Messages from Threads", selection: inbound(t),
                    options: [("", "As in Settings"), ("accept", "Accept"), ("ask", "Ask"), ("refuse", "Refuse")], id: "inbound")
            }
            if tv.runs.count > 1 {
                Rows("Runs") {
                    ForEach(tv.runs, id: \.id) { run in
                        Cell(run.machineName, value: "\(Fmt.clock(run.startedMs)) \u{2013} \(run.endedMs > 0 ? Fmt.clock(run.endedMs) : "now")")
                    }
                }
            }
        }
    }

    @ViewBuilder private func agent(_ t: ThreadVm, _ pick: ModelPick?) -> some View {
        if let pick {
            Cell("Agent", value: Fmt.harness(t.harness), chevron: true) { choosing = true }
                .modifier(OpensModels(pick: pick, open: $choosing))
                .accessibilityIdentifier("agent")
        } else {
            Cell("Agent", value: Fmt.harness(t.harness)).accessibilityIdentifier("agent")
        }
    }

    private func open(_ route: Route) {
        nav.threadDetails = nil
        nav.open(route)
    }

    private func inbound(_ t: ThreadVm) -> Binding<String> {
        Binding(get: { t.inbound }) { chosen in
            Task {
                await model.run(
                    .threadSetInbound(
                        .with {
                            $0.thread = t.id
                            $0.inbound = chosen
                        }))
            }
        }
    }
}

private struct ThreadModel: View {
    @Environment(AppModel.self) private var app
    let t: ThreadVm
    let model: String
    let picks: Bool

    var body: some View {
        let name = ModelLists.shared.name(t.harness, model)
        Group {
            if picks {
                let known = ModelLists.shared.models(t.harness).filter { !$0.hidden && $0.id != "default" }.map { ($0.id, $0.said) }
                PickCell(
                    "Model", selection: Binding(get: { model }, set: set), options: known.contains { $0.0 == model } ? known : [(model, name)] + known,
                    id: "model")
            } else {
                Cell("Model", value: name).accessibilityIdentifier("model")
            }
        }
        .loadsModels(t.harness)
    }

    private func set(_ chosen: String) {
        Task {
            await app.run(
                .threadSetModel(
                    .with {
                        $0.thread = t.id
                        $0.model = chosen
                    }))
        }
    }
}
