import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

extension QuestionVm {
    /// A project asks to use machines (design system 72): one machine an item, each with the three fixed answers.
    var isMachineAsk: Bool { action == "machine" && !machines.isEmpty && machines.count == items.count }

    /// What item `i` folds to once answered (design system 71).
    func folded(_ i: Int, _ a: AnswerVm?) -> QuestionFold.Line {
        let chosen = (a?.chosen ?? []).map { Int($0) }
        if isMachineAsk, machines.indices.contains(i) {
            return QuestionFold.machine(name: machines[i].name, system: Fmt.system(machines[i].os), choice: chosen.first ?? -1)
        }
        guard items.indices.contains(i) else { return QuestionFold.Line(small: "", said: "", no: false) }
        let it = items[i]
        let policy = from == "policy"
        return QuestionFold.line(
            small: QuestionFold.small(policy: policy, detail: detail, header: it.header, prompt: it.prompt), policy: policy,
            options: it.options.map(\.label), chosen: chosen, text: a?.text ?? "")
    }
}

/// The machine a project asks to use: its glyph, its name, and its system with whether it is online now.
struct MachineHead: View {
    @Environment(Client.self) private var client
    let machine: QuestionMachineVm

    var body: some View {
        let online = client.fleet().machines.first { $0.id == machine.id }?.online ?? false
        let words = [Fmt.system(machine.os), online ? "Online" : "Offline"].filter { !$0.isEmpty }
        HStack(spacing: 12) {
            Image(systemName: "desktopcomputer")
                .font(.scaled(size: 18))
                .foregroundStyle(Theme.text)
                .frame(width: 44, height: 44)
                .background(Circle().fill(Theme.bg))
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 1) {
                Text(machine.name)
                    .font(.scaled(size: 19, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                HStack(spacing: 6) {
                    Circle().fill(online ? Theme.text : Theme.text3).frame(width: 8, height: 8)
                    Text(words.joined(separator: " \u{00B7} "))
                        .font(.scaled(size: 16))
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                }
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 12)
        .padding(.top, 8)
        .padding(.bottom, 6)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("question-machine")
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}
