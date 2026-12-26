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
        case .login(let l): About(ask: l.words, from: l.machineName)
        case .question(let q, _):
            About(ask: Fmt.nice(q.items.first?.prompt ?? ""), from: q.projectName.isEmpty ? "Coordinator" : q.projectName, project: q.project, thread: q.thread)
        case .step(let a):
            About(
                ask: a.words.question, from: a.projectName.isEmpty ? a.action == "pair" ? "New machine" : "Coordinator" : a.projectName, project: a.project,
                thread: a.thread)
        }
    }

    func isNamed(_ given: String) -> Bool {
        if case .question(_, let step?) = self, step == given { return true }
        return id == given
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
    var words: String { "Sign in to \(Fmt.loginName(harness))\(machine == "coordinator" ? " for the coordinator" : " on \(machineName)")" }
}
