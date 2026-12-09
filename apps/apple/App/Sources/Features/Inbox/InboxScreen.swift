import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Inbox (design system 3, one column on iPhone, iPad and the Mac): the open questions under "Needs you", then Setup,
/// what only you can do. Every question and setup step can be deleted (design system 64): swiped left, or with
/// Delete in the Mac's right-click menu; it folds to "Deleted · Undo" and is sent five seconds later.
struct InboxScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.openURL) private var openURL

    var body: some View {
        let inbox = client.inbox()
        let deletes = InboxDeletes.shared
        let settled = Held.shared.settled
        let live = inbox.pending
        let kept = settled.values.map(\.approval).filter { s in !live.contains { $0.id == s.id } }
        let pending = (live + kept)
            .filter { !deletes.gone.contains($0.id) }
            .sorted { $0.createdMs > $1.createdMs }
        let questions = inbox.questions.filter { !deletes.gone.contains($0.id) }
        let setup = pending.filter { $0.question.isEmpty }
        Loading(ready: inbox.loaded, failed: client.loadFailure("Inbox", loaded: inbox.loaded, model: model)) {
            if questions.isEmpty, setup.isEmpty, inbox.logins.isEmpty {
                StateView(scene: .inbox, title: "Nothing needs you")
            } else {
                list(questions: questions, own: inbox.logins, setup: setup)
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

    /// One native list, so rows swipe the system's way: question panels with their project and thread above them,
    /// then the Setup rows drawn as one rounded group.
    private func list(questions: [QuestionVm], own: [LoginVm], setup: [ApprovalVm]) -> some View {
        let deletes = InboxDeletes.shared
        let rows = own.count + setup.count
        return List {
            if !questions.isEmpty {
                Text("Needs you").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text2)
                    .padding(.leading, 6).padding(.top, 4)
                    .inboxRow(top: 0, bottom: 8)
                ForEach(questions, id: \.id) { q in
                    Group {
                        if deletes.undoable.contains(q.id) {
                            InboxDeletedLine(id: q.id)
                        } else {
                            question(q)
                                .deletable("delete-question") { deletes.dismiss(q, model: model) }
                        }
                    }
                    .inboxRow(top: 0, bottom: 18)
                }
            }
            if rows > 0 {
                Header(text: "Setup")
                    .inboxRow(top: questions.isEmpty ? 0 : 4, bottom: 0)
                ForEach(Array(own.enumerated()), id: \.element.id) { i, l in
                    login(l)
                        .setupCell(index: i, count: rows)
                        .inboxRow(top: 0, bottom: 0)
                }
                ForEach(Array(setup.enumerated()), id: \.element.id) { i, a in
                    Group {
                        if deletes.undoable.contains(a.id) {
                            InboxDeletedLine(id: a.id, tall: true)
                        } else {
                            InboxCard(approval: a, settled: Held.shared.settled[a.id]?.word)
                                .deletable("delete-step") { deletes.deny(a, model: model) }
                        }
                    }
                    .setupCell(index: own.count + i, count: rows)
                    .inboxRow(top: 0, bottom: 0)
                }
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .contentMargins(.horizontal, Theme.S.edge, for: .scrollContent)
        .contentMargins(.bottom, 140, for: .scrollContent)
        .environment(\.defaultMinListRowHeight, 0)
        .animation(.snappy(duration: 0.3), value: questions.map(\.id) + setup.map(\.id))
        .animation(.easeOut(duration: 0.25), value: deletes.undoable)
        .region("inbox-list")
        .refreshable { await client.refresh([Streams.inbox, Streams.fleet]) }
    }

    private func question(_ q: QuestionVm) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text([q.projectName, q.from == "coordinator" ? "Coordinator" : q.threadTitle].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                    .lineLimit(1)
                Spacer(minLength: 8)
                Text(Fmt.age(q.createdMs)).font(Theme.mono(15))
            }
            .font(.scaled(size: 16))
            .foregroundStyle(Theme.text2)
            .padding(.horizontal, 6)
            QuestionPanel(q: q, from: "inbox")
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("inbox-question")
    }

    private func login(_ l: LoginVm) -> some View {
        HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: Theme.mac ? 2 : 3) {
                Text(l.machineName).font(Theme.F.inboxMeta).foregroundStyle(Theme.text2).lineLimit(1)
                Text("Sign in to \(Fmt.loginName(l.harness))\(l.machine == "coordinator" ? " for the coordinator" : "")")
                    .font(Theme.F.inboxAction)
                    .lineLimit(1)
                Text(l.code).font(Theme.F.inboxActionMono).foregroundStyle(Theme.text2)
                    .textSelection(.enabled)
            }
            Spacer(minLength: 8)
            Button("Open") { if let u = URL(string: l.url) { openURL(u) } }
                .buttonStyle(.pillPrimary)
                .accessibilityIdentifier("open-login")
        }
        .padding(.leading, Theme.mac ? 12 : 18)
        .padding(.trailing, Theme.mac ? 12 : 16)
        .padding(.top, Theme.mac ? 10 : 14)
        .padding(.bottom, Theme.mac ? 11 : 15)
        .accessibilityIdentifier("inbox-row")
    }
}

extension View {
    /// A row of the Inbox's list: no system background, separator or inset, only the given space above and below.
    fileprivate func inboxRow(top: CGFloat, bottom: CGFloat) -> some View {
        listRowInsets(EdgeInsets(top: top, leading: 0, bottom: bottom, trailing: 0))
            .listRowSeparator(.hidden)
            .listRowBackground(Color.clear)
    }

    /// One cell of the Setup group: the group's fill, its corners only on the first and last cell, a hairline above
    /// every cell but the first.
    fileprivate func setupCell(index: Int, count: Int) -> some View {
        let r = Theme.R.group
        let shape = UnevenRoundedRectangle(
            topLeadingRadius: index == 0 ? r : 0, bottomLeadingRadius: index == count - 1 ? r : 0,
            bottomTrailingRadius: index == count - 1 ? r : 0, topTrailingRadius: index == 0 ? r : 0, style: .continuous)
        return frame(maxWidth: .infinity, alignment: .leading)
            .background(shape.fill(Theme.group))
            .overlay(alignment: .top) { if index > 0 { Sep() } }
            .clipShape(shape)
    }

    /// Delete on the trailing swipe (a full swipe deletes, as in Mail), in the gray of the project row's actions, and
    /// in the Mac's right-click menu.
    fileprivate func deletable(_ id: String, _ delete: @escaping () -> Void) -> some View {
        swipeActions(edge: .trailing, allowsFullSwipe: true) {
            Button(action: delete) { Label("Delete", systemImage: "trash") }
                .tint(Theme.bg4)
                .accessibilityIdentifier(id)
        }
        #if os(macOS)
            .contextMenu {
                Button(action: delete) { Label("Delete", systemImage: "trash") }
                    .accessibilityIdentifier("menu-\(id)")
            }
        #endif
    }
}

/// An iPhone Inbox row: a dark grouped cell with the meta and age, the action (21 pt semibold, or mono for a command),
/// what it does, then Deny (glass) and Approve (white, with the Face ID glyph for production) side by side. A tap
/// anywhere else opens the approval sheet. Once decided it cross-fades to its result line and stays until the rows
/// collapse.
struct InboxCard: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let approval: ApprovalVm
    var settled: String?
    @State private var error = ""

    var body: some View {
        let a = approval
        ZStack {
            if let settled {
                VStack(alignment: .leading, spacing: 4) {
                    summary(a, done: true)
                    HStack(spacing: 8) {
                        Image(systemName: settled == "Denied" ? "xmark" : "checkmark")
                            .font(.scaled(size: 14, weight: .semibold))
                        Text(settled).font(Theme.F.name)
                    }
                    .foregroundStyle(Theme.text2)
                    .frame(height: 36)
                    .padding(.top, 10)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
                .contentShape(Rectangle())
                .onTapGesture { Held.shared.touch() }
                .transition(.opacity)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("settled-row")
            } else {
                VStack(alignment: .leading, spacing: 4) {
                    Button {
                        nav.open(.approval(a.id))
                    } label: {
                        summary(a, done: false)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("inbox-row")
                    GlassEffectContainer {
                        Theme.pair {
                            Button("Deny") { Task { await Decide.deny(a, model: model) } }
                                .buttonStyle(PillButtonStyle(kind: .glass, large: false, fill: true))
                                .accessibilityIdentifier("row-deny")
                            Button {
                                Task { error = await Decide.approve(a, model: model) ?? "" }
                            } label: {
                                HStack(spacing: 6) {
                                    if Decide.faceID(a, model: model) { Image(systemName: "faceid") }
                                    Text(a.action == "peer_message" ? "Allow" : "Approve")
                                }
                            }
                            .buttonStyle(PillButtonStyle(kind: .approve, large: false, fill: true))
                            .accessibilityIdentifier("row-approve")
                        }
                    }
                    .offlineDimmed()
                    .padding(.top, 10)
                    if !error.isEmpty {
                        Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).accessibilityIdentifier("approve-error")
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
                .transition(.opacity)
            }
        }
        .animation(.easeInOut(duration: 0.25), value: settled)
    }

    /// Where it comes from and when, the amount or the action, and what it does. Once decided it all reads in text3.
    private func summary(_ a: ApprovalVm, done: Bool) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 8) {
                Text([a.projectName, a.threadWord].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                    .lineLimit(1)
                Spacer(minLength: 4)
                Text(Fmt.age(a.createdMs)).font(Theme.mono(14)).monospacedDigit()
            }
            .font(Theme.F.status)
            .foregroundStyle(done ? Theme.text3 : Theme.text2)
            Group {
                if let amount = a.amount {
                    Text(amount).font(Theme.mono(21, .semibold)).lineLimit(1)
                } else {
                    Text(a.actionText)
                        .font(a.isMono ? Theme.mono(15, .medium) : Theme.F.action)
                        .lineLimit(a.isMono ? 2 : 1)
                        .padding(.vertical, a.isMono ? 3 : 0)
                }
            }
            .foregroundStyle(done ? Theme.text3 : Theme.text)
            if !a.consequence.isEmpty {
                Text(a.consequence).font(Theme.F.status).foregroundStyle(done ? Theme.text3 : Theme.text2).lineLimit(1)
            }
        }
    }
}

/// Inbox while it loads cold: the "Needs you" label, then question panels in their final shape (meta line, the
/// question, two option rows, the footer row).
struct InboxSkeleton: View {
    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 0) {
                SkeletonBar(size: .small, width: 84)
                    .padding(.leading, 6)
                    .padding(.top, 6)
                    .padding(.bottom, 12)
                VStack(alignment: .leading, spacing: 18) {
                    ForEach(0..<2, id: \.self) { r in
                        VStack(alignment: .leading, spacing: 8) {
                            SkeletonBar(size: .small, width: [170, 140][r]).padding(.horizontal, 6)
                            VStack(alignment: .leading, spacing: 0) {
                                SkeletonBar(size: .custom(16), width: [230, 200][r])
                                    .padding(.horizontal, 16)
                                    .padding(.top, 10)
                                    .padding(.bottom, 14)
                                ForEach(0..<2, id: \.self) { k in
                                    VStack(alignment: .leading, spacing: 8) {
                                        SkeletonBar(size: .custom(16), width: [70, 96][k])
                                        SkeletonBar(size: .small, width: [120, 180][k])
                                    }
                                    .frame(maxWidth: .infinity, minHeight: 56, alignment: .leading)
                                    .padding(.horizontal, 16)
                                    .padding(.vertical, 12)
                                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(k == 0 ? Theme.bg3 : .clear))
                                }
                                SkeletonBar(size: .custom(14), width: 190)
                                    .padding(.horizontal, 16)
                                    .frame(height: 52)
                            }
                            .padding(8)
                            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.bg2))
                        }
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, Theme.S.edge)
        }
    }
}
