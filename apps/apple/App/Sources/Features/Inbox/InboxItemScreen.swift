import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// An Inbox row's page (design system 65): a step's page, a question's page or a sign-in's, with Delete in the bar for
/// what can be deleted.
struct InboxItemScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    /// The Mac: the page stands beside the list, so nothing is popped when its item goes.
    var split = false

    var body: some View {
        let inbox = client.inbox()
        let item = InboxItem.all(inbox) { _ in false }.first { $0.open == id }
        Group {
            if let q = inbox.questions.first(where: { $0.id == id }) {
                if q.isMachineAsk {
                    MachineAskPage(q: q).id(q.id)
                } else {
                    QuestionItemPage(q: q)
                }
            } else {
                ApprovalScreen(id: id)
            }
        }
        .environment(\.deskDialog, split)
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
        .toolbar {
            if let item, deletable(item) {
                if split { DeskBarCenter() }
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        remove(item)
                    } label: {
                        Image(systemName: "trash")
                    }
                    .keyboardShortcut(.delete, modifiers: .command)
                    .help("Delete (\u{2318}\u{232B})")
                    .accessibilityLabel("Delete")
                    .accessibilityIdentifier("item-delete")
                }
            }
        }
    }

    private func deletable(_ item: InboxItem) -> Bool {
        switch item {
        case .login: false
        case .question(let q, _): !InboxDeletes.shared.isOut(q.id) && HeldAnswers.shared.held[q.id] == nil && q.state == "open"
        case .step(let a): !InboxDeletes.shared.isOut(a.id) && !Held.shared.ids.contains(a.id) && a.status == "pending"
        }
    }

    private func remove(_ item: InboxItem) {
        switch item {
        case .question(let q, _): InboxDeletes.shared.dismiss(q, model: model)
        case .step(let a): InboxDeletes.shared.deny(a, model: model)
        case .login: return
        }
        if !split { nav.back() }
    }
}

/// A question's page: the head, the question as the title, then its options as rows and your own words.
struct QuestionItemPage: View {
    let q: QuestionVm

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                ItemHead(
                    project: q.project, projectName: q.projectName.isEmpty ? "Coordinator" : q.projectName,
                    from: q.from == "coordinator" ? "Coordinator" : q.threadTitle, createdMs: q.createdMs,
                    title: q.items.first?.prompt ?? "")
                QuestionPanel(q: q, from: "inbox", page: true)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 20)
            .padding(.top, 12)
            .padding(.bottom, 40)
            .frame(maxWidth: .infinity)
        }
        .scrollContentBackground(.hidden)
        .background(Theme.bg.ignoresSafeArea())
        .inlineTitle()
        .accessibilityIdentifier("question-page")
    }
}
