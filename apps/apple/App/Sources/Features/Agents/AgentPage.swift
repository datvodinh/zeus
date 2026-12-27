import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AgentPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let id: String

    var body: some View {
        let all = model.agents(client)
        ZStack {
            if let a = all?.first(where: { $0.harness == id || $0.record.id == id }) {
                AgentBody(a: a).bar(BarName(name: a.name, plain: true)) { Text(under(a)) }
            } else if all != nil {
                Gone(what: .agent).bar(BarName(name: "Agent", plain: true))
            } else {
                Loading(ready: false) {
                    EmptyView()
                } skeleton: {
                    RowBones(groups: [3, 2, 3])
                }
                .screen()
                .bar(BarName(name: Fmt.harness(id), plain: true))
            }
        }
        .modifier(WatchesAgents())
        .region("agent-detail")
    }

    private func under(_ a: AgentFacts) -> String {
        a.place.signed.isEmpty ? a.place.line : "Signed in on \(Fmt.count(a.place.signed.count, "machine"))"
    }
}

private struct AgentBody: View {
    @Environment(AppModel.self) private var model
    let a: AgentFacts

    var body: some View {
        let hosts = ModelPick.hostAgents.contains(a.harness) && (a.isHost || !a.on.isEmpty && !a.place.out)
        Page {
            if !Kit.wide { AgentMark(harness: a.harness, size: 64).padding(.top, 14).padding(.bottom, 18 - Kit.now.gap) }
            if hosts { RunsProjects(a: a) }
            if !a.on.isEmpty, !a.place.out {
                RunsThreads(a: a, headed: hosts)
                Limits(a: a)
                Rows("Without asking") {
                    free("Run tests", \.autoTests)
                    free("Edit files, open pull requests", \.autoEdits)
                    free("Install packages", \.autoPackages)
                }
            }
            if !a.on.isEmpty { SignedInOn(a: a) }
            if !a.off.isEmpty {
                AllowOn(a: a)
            } else if a.on.isEmpty {
                Text("Install \(a.name) on a machine and it shows here within a minute.")
                    .words(.sub)
                    .foregroundStyle(Theme.text2)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 18)
                    .accessibilityIdentifier("agent-nowhere")
            }
        }
    }

    private func free(_ label: String, _ key: WritableKeyPath<Protocol_V1_Agent, Bool>) -> some View {
        ToggleCell(label, isOn: Binding(get: { a.record[keyPath: key] }, set: { on in model.save(a.record) { $0[keyPath: key] = on } }))
    }
}

private struct RunsProjects: View {
    @Environment(AppModel.self) private var model
    let a: AgentFacts
    @State private var choosing = false

    var body: some View {
        let hosts = model.hosts
        let alone = a.place.host == 0 && hosts.allSatisfy { $0.harness == a.harness }
        Rows {
            ToggleCell(
                "Runs your projects",
                isOn: Binding(get: { a.place.host == 0 }, set: { on in model.save(hosts: CoordinatorHost.order.turn(hosts, a.harness, on: on)) }),
                id: "runs-projects"
            )
            .disabled(alone)
            if let at = a.place.host, hosts.indices.contains(at) {
                ModelCell(harness: a.harness, model: hosts[at].model, id: "host-model") { model.save(hosts: hosts.with($0, at: at)) }
                Cell("If it is busy", value: next(hosts, after: at), chevron: true) { choosing = true }.accessibilityIdentifier("open-hosts")
            }
        }
        .sheet(isPresented: $choosing) { HostsSheet() }
    }

    private func next(_ hosts: [CoordinatorHost], after at: Int) -> String {
        guard hosts.indices.contains(at + 1) else { return "No one" }
        let next = hosts[at + 1]
        return next.harness == a.harness ? Fmt.model(next.model) : AgentPlace.short(next.harness)
    }
}

private struct RunsThreads: View {
    @Environment(AppModel.self) private var model
    let a: AgentFacts
    let headed: Bool
    @State private var choosing = false

    var body: some View {
        let most = Int(a.record.maxParallel > 0 ? a.record.maxParallel : 3)
        Rows(headed ? "Threads" : "") {
            ModelCell(harness: a.harness, model: a.record.model, id: "agent-model") { picked in model.save(a.record) { $0.model = picked } }
            PickCell(
                headed ? "At once" : "Threads at once",
                selection: Binding(get: { most }, set: { most in model.save(a.record) { $0.maxParallel = Int32(most) } }),
                options: Set([1, 2, 3, 4, 5, most]).sorted().map { ($0, "\($0)") }, id: "agent-parallel")
            Cell("Runs on", value: MachinesSheet.words(a.record.machines), chevron: true) { choosing = true }
                .accessibilityIdentifier("agent-machines")
        }
        .sheet(isPresented: $choosing) {
            MachinesSheet(title: "Runs on", chosen: a.record.machines, only: a.on.map(\.name)) { names in model.save(a.record) { $0.machines = names } }
        }
    }
}

private struct Limits: View {
    let a: AgentFacts

    var body: some View {
        if a.session != nil || a.week != nil || a.key != nil {
            Rows {
                if let session = a.session { Meter(label: "This session", value: session.words(), part: session.used) }
                if let week = a.week { Meter(label: "This week", value: week.words(), part: week.used) }
                if let key = a.key {
                    let cap = key.spendCapUsd
                    Meter(
                        label: "API key today",
                        value: "$\(key.spendTodayUsd.formatted(.number.precision(.fractionLength(2))))"
                            + (cap > 0 ? " of $\(cap.formatted(.number.precision(.fractionLength(0))))" : ""),
                        part: cap > 0 ? key.spendTodayUsd / cap : 0)
                }
            }
            .region("usage")
        }
    }
}

private struct SignedInOn: View {
    let a: AgentFacts
    @State private var signing: SheetKey?

    var body: some View {
        Rows(a.place.out ? "Sign in on" : "Signed in on") {
            ForEach(a.on) { m in
                if m.sign?.state == "no", SignInSheet.signsIn(a.harness) {
                    Cell(m.name, action: { signing = SheetKey(id: m.id) }) { ActWords("Sign In") }.accessibilityIdentifier("agent-sign-in")
                } else {
                    Cell(m.name, value: m.sign?.words ?? "")
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("agent-machine")
                }
            }
        }
        .sheet(item: $signing) { SignInSheet(harness: a.harness, machine: $0.id) }
        .region("agent-signed-in")
    }
}

private struct AllowOn: View {
    @Environment(AppModel.self) private var model
    let a: AgentFacts

    var body: some View {
        Rows("Allow it on") {
            ForEach(a.off, id: \.id) { m in
                Cell(m.name, action: { Task { await model.run(m.allowing(a.harness)) } }) { ActWords("Allow") }.accessibilityIdentifier("allow-on")
            }
        }
    }
}
