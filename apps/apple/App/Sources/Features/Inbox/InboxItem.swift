import AppRules
import ClientKit
import CoreFFI
import Foundation

enum InboxItem: Identifiable, Equatable {
    case question(QuestionVm, step: String?)
    case step(ApprovalVm)
    case login(LoginVm)

    struct About {
        let ask: String
        let from: String
        var project = ""
        var thread = ""
        /// The code to compare or to type, or what would run.
        var fact = ""
        /// Whose page it is where no chat asks: a machine, and what it is to you.
        var machine = ""
        var kind = ""

        /// No chat asks for it, so it has a page of its own.
        var alone: Bool { project.isEmpty && thread.isEmpty }
    }

    var id: String {
        switch self {
        case .question(let q, _): q.id
        case .step(let a): a.id
        case .login(let l): l.id
        }
    }

    var createdMs: Int64 {
        switch self {
        case .question(let q, _): q.createdMs
        case .step(let a): a.createdMs
        case .login(let l): l.createdMs
        }
    }

    var about: About {
        switch self {
        case .login(let l): About(ask: l.words, from: l.machineName, fact: l.code, machine: l.machineName, kind: "Machine")
        case .question(let q, _):
            About(
                ask: Fmt.nice(q.items.first?.prompt ?? ""), from: q.projectName.isEmpty ? "Your project" : q.projectName, project: q.project, thread: q.thread,
                fact: q.isMachineAsk ? "" : StepWords.oneLine(q.detail))
        case .step(let a):
            approval(a, a.words)
        }
    }

    private func approval(_ a: ApprovalVm, _ words: StepWords) -> About {
        About(
            ask: words.question, from: a.projectName.isEmpty ? a.action == "pair" ? "New machine" : "Your project" : a.projectName, project: a.project,
            thread: a.thread, fact: words.fact, machine: words.machine, kind: words.machine.isEmpty ? "" : "New machine")
    }

    /// A question is also known by the step it stands for.
    var names: [String] {
        if case .question(let q, let step?) = self { return [q.id, step] }
        return [id]
    }

    var refusal: Params {
        switch self {
        case .login(let l):
            .signInClose(
                .with {
                    $0.machine = l.machine
                    $0.harness = l.harness
                })
        case .step(let a): a.answer(allows: false)
        case .question(let q, _):
            .questionAnswer(
                .with {
                    $0.id = q.id
                    $0.from = "inbox"
                    $0.dismiss = true
                })
        }
    }
}

extension InboxView {
    @MainActor var items: [InboxItem] {
        let asked = Set(questions.map(\.id))
        let out: (String) -> Bool = { Later.shared.isOut($0) || Answers.shared.isHeld($0) }
        let open: [InboxItem] = questions.filter { !out($0.id) }.map { q in .question(q, step: pending.first { $0.question == q.id }?.id) }
        let steps: [InboxItem] = pending.filter { !out($0.id) && !asked.contains($0.question) }.map { .step($0) }
        return (open + steps + logins.filter { !out($0.id) }.map { .login($0) }).sorted { $0.createdMs > $1.createdMs }
    }

    @MainActor var waiting: Int { loaded ? items.count : 0 }
}

extension ApprovalVm {
    var words: StepWords { StepWords(action: action, detail: detail, why: why, fingerprint: fingerprint, from: fromTitle, to: threadTitle) }

    func answer(allows: Bool, scope: String = "once") -> Params {
        .approvalResolve(
            .with {
                $0.id = id
                $0.decision = allows ? "allow" : "deny"
                $0.scope = scope
            })
    }
}

extension LoginVm {
    var words: String { "Sign in to \(Fmt.loginName(harness))\(machine == "coordinator" ? " for your projects" : " on \(machineName)")" }
}
