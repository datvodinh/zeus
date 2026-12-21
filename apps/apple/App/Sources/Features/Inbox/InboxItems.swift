import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One row of the Inbox (design system 65). A step that asks is one row, its question's; the row opens the step.
enum InboxItem: Identifiable {
    case question(QuestionVm, step: ApprovalVm?)
    case step(ApprovalVm)
    case login(LoginVm)

    var id: String {
        switch self {
        case .question(let q, _): q.id
        case .step(let a): a.id
        case .login(let l): l.id
        }
    }

    /// What the row opens: the step a question waits on, else the item itself.
    var open: String {
        switch self {
        case .question(let q, let step): step?.id ?? q.id
        default: id
        }
    }

    var createdMs: Int64 {
        switch self {
        case .question(let q, _): q.createdMs
        case .step(let a): a.createdMs
        case .login(let l): l.createdMs
        }
    }

    /// Everything that waits for you, newest first, less what is held after an approve or deleted.
    static func all(_ inbox: InboxView, out: (String) -> Bool) -> [Self] {
        let asked = Set(inbox.questions.map(\.id))
        let questions: [Self] = inbox.questions.compactMap { q in
            let step = inbox.pending.first { $0.question == q.id }
            if out(q.id) || step.map({ out($0.id) }) == true { return nil }
            return .question(q, step: step)
        }
        let steps: [Self] = inbox.pending
            .filter { !out($0.id) && !asked.contains($0.question) }
            .map { .step($0) }
        let logins: [Self] = inbox.logins.map { .login($0) }
        return (questions + steps + logins).sorted { $0.createdMs > $1.createdMs }
    }

    /// What a row says: the project, the ask, and where it comes from.
    var words: InboxWords {
        switch self {
        case .login(let l):
            return InboxWords(project: l.machineName, projectID: "", ask: Self.signIn(l), from: l.code, fromMono: true)
        case .question(let q, _):
            let from = q.from == "coordinator" ? "Coordinator" : q.threadTitle
            // A machine ask shows a computer, not the project's avatar: it is about the machine.
            if q.isMachineAsk {
                let ask = "Use \(MachineAccess.listed(q.machines.map(\.name)))?"
                return InboxWords(project: q.projectName, projectID: "", ask: ask, from: from, fromMono: false)
            }
            return InboxWords(
                project: q.projectName.isEmpty ? "Coordinator" : q.projectName, projectID: q.project,
                ask: q.items.first?.prompt ?? "", from: from, fromMono: false)
        case .step(let a):
            let project = a.projectName.isEmpty ? (a.action == "pair" ? "New machine" : "Approval") : a.projectName
            let ask = a.isMono ? (a.consequence.isEmpty ? a.actionText : a.consequence) : a.actionText
            let place = a.threadWord
            let mono = place.isEmpty && a.isMono
            return InboxWords(project: project, projectID: a.project, ask: ask, from: mono ? a.actionText : place, fromMono: mono)
        }
    }

    static func signIn(_ l: LoginVm) -> String {
        "Sign in to \(Fmt.loginName(l.harness))\(l.machine == "coordinator" ? " for the coordinator" : "")"
    }
}

struct InboxWords {
    let project: String
    let projectID: String
    let ask: String
    let from: String
    let fromMono: Bool
}
