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
        Page {
            if !Kit.wide { AgentMark(harness: a.harness, size: 64).padding(.top, 14).padding(.bottom, 18 - Kit.now.gap) }
            if !a.on.isEmpty, !a.place.out {
                Limits(a: a)
                Rows {
                    ModelCell(harness: a.harness, model: a.record.model, id: "agent-model") { picked in model.save(a.record) { $0.model = picked } }
                }
            }
            if !a.on.isEmpty || !a.off.isEmpty {
                AgentMachines(a: a)
            } else {
                Text("Install \(a.name) on a machine and it shows here within a minute.")
                    .words(.sub)
                    .foregroundStyle(Theme.text2)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 18)
                    .accessibilityIdentifier("agent-nowhere")
            }
        }
    }
}

private struct Limits: View {
    @Environment(AppModel.self) private var model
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
                    let spend = Int(model.setting(\.dailySpendCapUsd, 0))
                    PickCell(
                        "Most a day",
                        selection: Binding(get: { spend }, set: { v in model.changeSettings { $0.dailySpendCapUsd = Double(v) } }),
                        options: SettingsWords.numbers([0, 5, 10, 20, 50, 100], with: spend) { $0 == 0 ? "No limit" : "$\($0)" }, id: "key-spend")
                }
            }
            .region("usage")
        }
    }
}

private struct AgentMachines: View {
    @Environment(AppModel.self) private var model
    let a: AgentFacts
    @State private var signing: SheetKey?

    var body: some View {
        let names = a.on.map(\.name)
        let on = a.record.machines.isEmpty ? names : names.filter(a.record.machines.contains)
        Rows("Machines") {
            ForEach(a.on) { m in
                if m.sign?.state == "no", SignInSheet.signsIn(a.harness) {
                    Cell(m.name, sub: "Not signed in", action: { signing = SheetKey(id: m.id) }) { ActWords("Sign In") }
                        .accessibilityIdentifier("agent-sign-in")
                } else {
                    ToggleCell(m.name, sub: m.sign?.words ?? "", isOn: uses(m.name, on: on, of: names), id: "machine-\(m.name)")
                        .disabled(on == [m.name])
                }
            }
            ForEach(a.off, id: \.id) { m in
                ToggleCell(m.name, isOn: Binding(get: { false }, set: { _ in Task { await model.run(m.allowing(a.harness)) } }), id: "allow-on")
            }
        }
        .sheet(item: $signing) { SignInSheet(harness: a.harness, machine: $0.id) }
        .region("agent-machines")
    }

    private func uses(_ name: String, on: [String], of names: [String]) -> Binding<Bool> {
        Binding {
            on.contains(name)
        } set: { now in
            let next = names.filter { $0 == name ? now : on.contains($0) }
            if !next.isEmpty { model.save(a.record) { $0.machines = next.count == names.count ? [] : next } }
        }
    }
}
