import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A project asks to use a machine (design system 72): what it is, then Allow Once, Always Allow or Don't Allow,
/// pinned to the bottom on iPhone. Several machines are answered one at a time, and the answers go together.
struct MachineAskPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    /// The Mac: the page stands beside the list, so nothing is popped, and it waits out the Undo with its buttons off.
    @Environment(\.deskDialog) private var beside
    let q: QuestionVm
    @State private var picked: [Int] = []
    @State private var error = ""

    private var step: Int { min(picked.count, max(q.machines.count - 1, 0)) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                if q.machines.indices.contains(step) { detail(q.machines[step]) }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 20)
            .frame(maxWidth: .infinity)
        }
        .scrollContentBackground(.hidden)
        .scrollBounceBehavior(.basedOnSize)
        .safeAreaBar(edge: .bottom, spacing: 0) {
            buttons
                .offlineDimmed()
                .padding(.horizontal, 20)
                .padding(.top, 8)
                .padding(.bottom, 12)
        }
        .background(Theme.bg.ignoresSafeArea())
        .inlineTitle()
        .region("machine-page")
    }

    @ViewBuilder
    private func detail(_ m: QuestionMachineVm) -> some View {
        let online = client.fleet().machines.first { $0.id == m.id }?.online ?? false
        ItemHead(
            project: "", projectName: q.projectName, from: q.from == "coordinator" ? "Coordinator" : q.threadTitle,
            createdMs: q.createdMs, title: "Let \(q.projectName) use \(m.name)?"
        )
        .padding(.top, 12)
        Text("Its agents will run commands and change files there.")
            .font(.scaled(size: 17))
            .foregroundStyle(Theme.text2)
            .padding(.top, 6)
        Group2 {
            Cell("Machine", value: m.name)
            if !m.os.isEmpty {
                Sep()
                Cell("System", value: Fmt.system(m.os))
            }
            Sep()
            Cell("Status", value: online ? "Online" : "Offline").accessibilityIdentifier("machine-status")
            if !q.thread.isEmpty {
                Sep()
                Cell("For", action: { nav.open(.thread(q.thread)) }) { Text(q.threadTitle) }
                    .accessibilityIdentifier("machine-thread")
            }
        }
        .padding(.top, 18)
        if !error.isEmpty {
            Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote).padding(.top, 12)
                .accessibilityIdentifier("machine-error")
        }
    }

    /// The main answer first: a column on iPhone, a row on the Mac, where 1, 2 and 3 answer.
    private var buttons: some View {
        let layout = Theme.mac ? AnyLayout(HStackLayout(spacing: 10)) : AnyLayout(VStackLayout(spacing: 10))
        return VStack(spacing: 10) {
            if q.machines.count > 1 {
                Text("\(step + 1) of \(q.machines.count)")
                    .font(.scaled(size: 13))
                    .monospacedDigit()
                    .foregroundStyle(Theme.text2)
                    .accessibilityIdentifier("machine-step")
            }
            GlassEffectContainer {
                layout {
                    Button("Allow Once") { answer(QuestionFold.allowOnce) }
                        .buttonStyle(.pillPrimaryLarge)
                        .keyboardShortcut("1", modifiers: [])
                        .accessibilityIdentifier("machine-once")
                    Button("Always Allow") { answer(QuestionFold.alwaysAllow) }
                        .buttonStyle(.pillLarge)
                        .keyboardShortcut("2", modifiers: [])
                        .accessibilityIdentifier("machine-always")
                    Button("Don't Allow") { answer(QuestionFold.dontAllow) }
                        .buttonStyle(.pillDestructiveLarge)
                        .keyboardShortcut("3", modifiers: [])
                        .accessibilityIdentifier("machine-deny")
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: beside ? .trailing : Theme.mac ? .leading : .center)
        .disabled(HeldAnswers.shared.held[q.id] != nil)
    }

    private func answer(_ choice: Int) {
        let all = picked + [choice]
        error = ""
        guard all.count >= q.machines.count else {
            withAnimation(.move) { picked = all }
            return
        }
        let answers = all.map { AnswerVm(chosen: [Int32($0)], text: "") }
        let said = all.count > 1 ? "Answered" : QuestionFold.machineSaid(choice)
        guard all.contains(QuestionFold.alwaysAllow) else {
            let id = q.id
            HeldAnswers.shared.hold(q, answers, from: "inbox", model: model)
            model.show(said, action: "Undo") { HeldAnswers.shared.undo(id) }
            if !beside { nav.back() }
            return
        }
        // Always Allow is confirmed with Face ID, and that is the confirmation: no undo hold.
        Task {
            guard let client = model.client else { return }
            do {
                try await ApproveDraft.stepped(HeldAnswers.request(q, answers, from: "inbox"), client: client, model: model)
                model.haptic(.success)
                model.show(said)
                if !beside { nav.back() }
            } catch {
                picked = []
                self.error = error.localizedDescription
            }
        }
    }
}
