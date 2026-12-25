import AppRules
import ClientKit
import CoreFFI

extension ThreadView {
    var machine: String { runs.last?.machineName ?? "" }

    var step: PlanCount? {
        guard let t = thread else { return nil }
        return PlanCount(steps: plan.map(\.state), done: t.phase() == .done, now: Int(t.planNow), total: Int(t.planTotal))
    }

    var stepWords: String {
        guard let step, plan.indices.contains(step.at - 1) else { return "" }
        return plan[step.at - 1].text
    }

    var place: String {
        guard let t = thread else { return "" }
        if t.phase() == .paused { return "Paused" }
        guard let step else { return machine.isEmpty ? "" : "On \(machine)" }
        return machine.isEmpty ? step.words : "\(step.words) on \(machine)"
    }

    var moved: (from: String, to: String)? {
        let names = runs.map(\.machineName).filter { !$0.isEmpty }
        guard let i = names.indices.dropFirst().last(where: { names[$0] != names[$0 - 1] }) else { return nil }
        return (names[i - 1], names[i])
    }

    var branch: String? { pulls.last { !$0.head.isEmpty }?.head }
}

extension ThreadTarget {
    func candidates(_ items: [Item]) -> [Candidate] {
        items.compactMap { item in
            switch (kind, item) {
            case (.report, .relay(let id, let ts, _, _, _)): Candidate(id: id, ts: ts)
            case (.sent, .you(let id, let ts, _, _, let author, _, _)) where author == "coordinator": Candidate(id: id, ts: ts)
            default: nil
            }
        }
    }
}

extension ModelPick {
    @MainActor
    static func of(_ t: ThreadVm?, _ model: AppModel) -> Self? {
        guard let t, threadAgents.contains(t.harness), t.state != "done" else { return nil }
        return Self(harness: t.harness, model: t.model, agents: threadAgents) { harness, chosen in
            Task {
                await model.run(
                    .threadSetModel(
                        .with {
                            $0.thread = t.id
                            $0.model = chosen
                            if harness != t.harness { $0.harness = harness }
                        }))
            }
        }
    }
}
