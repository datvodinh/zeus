import AppRules
import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI

struct AskHead {
    var look: Look?
    var who = ""
    var at = ""
    var opens: (() -> Void)?
    /// It stands on a page of its own (`InboxAlone`).
    var alone = false
}

struct ItemAsk: View {
    let item: InboxItem
    let head: AskHead
    let undone: @MainActor () -> Void
    let leaves: @MainActor () -> Void
    let decide: (_ a: ApprovalVm, _ allows: Bool, _ scope: String) -> Void
    let close: () -> Void

    var body: some View {
        switch item {
        case .question(let q, _):
            Ask(q: q, from: .inbox, who: head.who, look: head.look, at: head.at, opens: head.opens, undone: undone, leaves: leaves).id(q.id)
        case .step(let a): StepAsk(a: a, head: head) { decide(a, $0, $1) }.id(a.id)
        case .login(let l): LoginAsk(l: l, head: head, close: close).id(l.id)
        }
    }
}
