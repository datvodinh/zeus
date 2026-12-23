import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Inbox (design system 65): Getting started while it lasts, then one mail-style list of what waits for you, newest
/// first. A row opens its page; on the Mac the page stands beside the list (`DeskInbox`) and Getting started keeps
/// out of that column. A row is deleted by a swipe left or its hold menu (design system 64), with Undo for five seconds.
struct InboxScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    /// The Mac: the row whose page is open beside the list, and what a click on a row does in place of pushing its page.
    var selected: String?
    var pick: ((String) -> Void)?

    var body: some View {
        let inbox = client.inbox()
        let deletes = InboxDeletes.shared
        let held = Held.shared.ids
        let answering = HeldAnswers.shared.held
        let items = InboxItem.all(inbox) { deletes.isOut($0) || held.contains($0) || answering[$0] != nil }
        Loading(ready: inbox.loaded, failed: client.loadFailure("Inbox", loaded: inbox.loaded, model: model)) {
            VStack(spacing: 0) {
                if selected == nil {
                    GettingStarted().frame(maxWidth: Theme.mac ? DeskLook.card : .infinity)
                }
                if items.isEmpty {
                    StateView(scene: .inbox, title: "Nothing needs you")
                } else {
                    list(items)
                }
            }
        } skeleton: {
            InboxSkeleton()
        }
        .screen()
        .navigationTitle("Inbox")
        .inlineTitle()
        .connectionCapsule()
        .sensoryFeedback(.impact(weight: .light), trigger: deletes.undoable.count) { was, now in now > was }
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
        .onChange(of: inbox.questions.map(\.id) + inbox.pending.map(\.id)) { _, ids in deletes.forget(keeping: Set(ids)) }
    }

    /// One native list, so rows swipe the system's way.
    private func list(_ items: [InboxItem]) -> some View {
        List {
            ForEach(Array(items.enumerated()), id: \.element.id) { i, it in
                Button {
                    if let pick { pick(it.open) } else { nav.open(.inboxItem(it.open)) }
                } label: {
                    InboxRowView(item: it, first: i == 0)
                }
                .buttonStyle(InboxPress())
                .accessibilityIdentifier(identifier(it))
                .accessibilityAddTraits(selected == it.open ? .isSelected : [])
                .listRowInsets(EdgeInsets())
                .listRowSeparator(.hidden)
                .listRowBackground(Theme.overlay(selected == it.open ? 0.1 : 0))
                .deletable(it, model: model)
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .contentMargins(.horizontal, Theme.mac ? 8 : 0, for: .scrollContent)
        .contentMargins(.bottom, 140, for: .scrollContent)
        .environment(\.defaultMinListRowHeight, 0)
        .animation(.settle, value: items.map(\.id))
        .region("inbox-list")
        .refreshable { await client.refresh([Streams.inbox, Streams.fleet]) }
    }

    private func identifier(_ it: InboxItem) -> String {
        if case .question = it { return "inbox-question" }
        return "inbox-row"
    }
}

extension View {
    /// Delete on the trailing swipe (a full swipe deletes, as in Mail), in red, and in the hold menu (right-click on
    /// the Mac). A question closes without an answer, a step is denied; a sign-in has no Delete.
    @ViewBuilder
    fileprivate func deletable(_ it: InboxItem, model: AppModel) -> some View {
        switch it {
        case .question(let q, _):
            deleteActions("delete-question") { InboxDeletes.shared.dismiss(q, model: model) }
        case .step(let a):
            deleteActions("delete-step") { InboxDeletes.shared.deny(a, model: model) }
        case .login:
            self
        }
    }

    private func deleteActions(_ id: String, _ delete: @escaping () -> Void) -> some View {
        swipeActions(edge: .trailing, allowsFullSwipe: true) {
            Button(role: .destructive, action: delete) { Label("Delete", systemImage: "trash") }
                .tint(Theme.danger)
                .accessibilityIdentifier(id)
        }
        .contextMenu {
            Button(role: .destructive, action: delete) { Label("Delete", systemImage: "trash") }.accessibilityIdentifier("menu-\(id)")
        }
    }
}

/// Inbox while it loads cold: rows in their final shape (avatar, project and age, two lines of ask, where from).
struct InboxSkeleton: View {
    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(0..<4, id: \.self) { r in
                    HStack(alignment: .top, spacing: 12) {
                        Circle().fill(Theme.bg3).frame(width: 44, height: 44)
                        VStack(alignment: .leading, spacing: 8) {
                            SkeletonBar(size: .custom(16), width: [120, 96, 140, 110][r])
                            SkeletonBar(size: .custom(16), width: [260, 220, 240, 200][r])
                            SkeletonBar(size: .small, width: [150, 120, 170, 130][r])
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.vertical, 12)
                }
                Spacer(minLength: 0)
            }
        }
    }
}
