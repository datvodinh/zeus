import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Inbox: the only place approvals happen. Groups Production, Staging, Sign In, Messages and Dev, Mail-style rows.
struct InboxScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    @State private var query = ""
    @State private var selected: String?

    var body: some View {
        let inbox = client.inbox()
        let held = Held.shared.ids
        let settled = Held.shared.settled
        let live = inbox.pending.filter { nav.compact ? true : !held.contains($0.id) }
        let kept = nav.compact ? settled.values.map(\.approval).filter { s in !live.contains { $0.id == s.id } } : []
        let pending = (live + kept)
            .filter { matches($0) }
            .sorted { $0.createdMs > $1.createdMs }
        let messages = pending.filter { $0.action == "peer_message" }
        let asks = pending.filter { $0.action != "peer_message" }
        let prod = asks.filter { $0.env == "prod" }
        let staging = asks.filter { $0.env == "staging" }
        let dev = asks.filter { $0.env != "prod" && $0.env != "staging" }
        let ordered = prod + staging + messages + dev
        Group {
            if nav.compact {
                let questions = inbox.questions.filter { matches($0) }
                let setup = ordered.filter { $0.question.isEmpty }
                let signIns = inbox.logins.filter { SignIn.shared($0.id) != nil }
                let own = inbox.logins.filter { SignIn.shared($0.id) == nil }
                Loading(ready: inbox.loaded, failed: client.loadFailure("Inbox", loaded: inbox.loaded, model: model)) {
                    if questions.isEmpty, setup.isEmpty, inbox.logins.isEmpty, query.isEmpty {
                        StateView(scene: .inbox, title: "Nothing needs you")
                    } else if questions.isEmpty, setup.isEmpty, inbox.logins.isEmpty {
                        StateView(scene: .search, title: "No results for \u{201C}\(query)\u{201D}")
                    } else {
                        phoneList(questions: questions, signIns: signIns, own: own, setup: setup)
                    }
                } skeleton: {
                    InboxSkeleton()
                }
                .screen()
            } else {
                HStack(spacing: 0) {
                    ScrollView {
                        LazyVStack(alignment: .leading, spacing: 0) {
                            wideSection("Production", prod)
                            wideSection("Staging", staging)
                            if !inbox.logins.isEmpty {
                                head("Sign In")
                                ForEach(inbox.logins) { l in
                                    login(l)
                                        .background(RoundedRectangle(cornerRadius: Theme.R.macRow).fill(selected == l.id ? Theme.macRowOn : .clear))
                                        .contentShape(Rectangle())
                                        .onTapGesture { selected = l.id }
                                }
                            }
                            wideSection("Messages", messages)
                            wideSection("Dev", dev, approveAll: true)
                        }
                        .padding(.horizontal, 10)
                        .padding(.vertical, 6)
                    }
                    .frame(width: 330)
                    .region("inbox-list")
                    Rectangle().fill(Theme.macLine).frame(width: 0.5)
                    Group {
                        if let id = selected ?? ordered.first?.id {
                            ApprovalScreen(id: id) { after in selected = next(after, ordered) }
                                .id(id)
                        } else {
                            EmptyState(title: "Nothing needs you")
                        }
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                }
                .background(Theme.bg.ignoresSafeArea())
            }
        }
        .searchable(!nav.compact, text: $query)
        .navigationTitle("Inbox")
        .inlineTitle()
        .connectionCapsule()
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
        .onChange(of: nav.path) { _, p in
            if case .approval(let id)? = p.last, !nav.compact {
                selected = id
                nav.path = []
            }
        }
    }

    /// The Inbox on iPhone (design system 3): question panels under "Needs you", each with its project and thread
    /// above it, then setup tasks (pairing a computer, a sign-in) as grouped rows.
    private func phoneList(questions: [QuestionVm], signIns: [LoginVm], own: [LoginVm], setup: [ApprovalVm]) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                if !questions.isEmpty || !signIns.isEmpty {
                    Text("Needs you").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text2)
                        .padding(.leading, 6).padding(.top, 4).padding(.bottom, 8)
                    VStack(alignment: .leading, spacing: 18) {
                        ForEach(questions, id: \.id) { q in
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
                        ForEach(signIns, id: \.id) { l in
                            let n = SignIn.waiting(l.harness, model, client)
                            VStack(alignment: .leading, spacing: 8) {
                                HStack(alignment: .firstTextBaseline) {
                                    Text(n > 0 ? "\(Fmt.harness(l.harness)) \u{00B7} \(n == 1 ? "1 thread" : "\(n) threads")" : Fmt.harness(l.harness))
                                        .lineLimit(1)
                                    Spacer(minLength: 8)
                                    if l.createdMs > 0 { Text(Fmt.age(l.createdMs)).font(Theme.mono(15)) }
                                }
                                .font(.scaled(size: 16))
                                .foregroundStyle(Theme.text2)
                                .padding(.horizontal, 6)
                                SignInPanel(harness: l.harness, waiting: n)
                            }
                            .accessibilityElement(children: .contain)
                            .accessibilityIdentifier("inbox-sign-in")
                        }
                    }
                }
                if !setup.isEmpty || !own.isEmpty {
                    Group2(head: "Setup") {
                        ForEach(Array(own.enumerated()), id: \.element.id) { i, l in
                            if i > 0 { Sep() }
                            login(l)
                        }
                        ForEach(Array(setup.enumerated()), id: \.element.id) { i, a in
                            if i > 0 || !own.isEmpty { Sep() }
                            InboxCard(approval: a, settled: Held.shared.settled[a.id]?.word)
                        }
                    }
                    .padding(.top, questions.isEmpty && signIns.isEmpty ? 0 : 22)
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 4)
            .padding(.bottom, 140)
            .animation(.snappy(duration: 0.3), value: questions.map(\.id))
        }
        .screen()
        .region("inbox-list")
        .refreshable { await client.refresh([Streams.inbox, Streams.fleet]) }
    }

    private func head(_ title: String, approveAll ids: [String]? = nil) -> some View {
        HStack(alignment: .firstTextBaseline) {
            Text(title).font(Theme.F.sectionTitle).foregroundStyle(Theme.mac ? Theme.text2 : Theme.text)
            Spacer()
            if let ids {
                Button("Approve All") {
                    let list = client.inbox().pending.filter { ids.contains($0.id) }
                    Held.shared.approve(list, model: model, label: "Approved \(ids.count)")
                }
                .font(.scaled(size: Theme.mac ? 13 : 17, weight: Theme.mac ? .medium : .regular))
                .foregroundStyle(Theme.mac ? Theme.text : Theme.text2)
                .buttonStyle(.plain)
                .accessibilityIdentifier("approve-all")
            }
        }
        .textCase(nil)
        .padding(.horizontal, Theme.mac ? 2 : 4)
        .padding(.top, Theme.mac ? 14 : 10)
        .padding(.bottom, Theme.mac ? 6 : 4)
    }

    @ViewBuilder
    private func wideSection(_ title: String, _ list: [ApprovalVm], approveAll: Bool = false) -> some View {
        if !list.isEmpty {
            head(title, approveAll: approveAll ? list.map(\.id) : nil)
            ForEach(Array(list.enumerated()), id: \.element.id) { i, a in
                let on = (selected ?? "") == a.id
                if i > 0, !on, (selected ?? "") != list[i - 1].id {
                    Rectangle().fill(Color.white.opacity(0.07)).frame(height: 0.5).padding(.horizontal, 12)
                }
                InboxRow(approval: a)
                    .background(RoundedRectangle(cornerRadius: Theme.R.macRow, style: .continuous).fill(on ? Theme.macRowOn : .clear))
                    .contentShape(Rectangle())
                    .onTapGesture { selected = a.id }
            }
        }
    }

    private func matches(_ q: QuestionVm) -> Bool {
        query.isEmpty || "\(q.projectName) \(q.threadTitle) \(q.items.map(\.prompt).joined(separator: " "))".localizedCaseInsensitiveContains(query)
    }

    private func matches(_ a: ApprovalVm) -> Bool {
        query.isEmpty || "\(a.projectName) \(a.threadTitle) \(a.detail) \(a.action)".localizedCaseInsensitiveContains(query)
    }

    private func next(_ after: String, _ ordered: [ApprovalVm]) -> String? {
        guard let i = ordered.firstIndex(where: { $0.id == after }) else { return nil }
        if i + 1 < ordered.count { return ordered[i + 1].id }
        return i > 0 ? ordered[i - 1].id : nil
    }

    private func login(_ l: LoginVm) -> some View {
        HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: Theme.mac ? 2 : 3) {
                Text(l.machineName).font(Theme.F.inboxMeta).foregroundStyle(Theme.text2).lineLimit(1)
                Text("Sign in to \(Fmt.loginName(l.harness))\(l.machine == "coordinator" ? " for the coordinator" : l.paste ? " for every machine" : "")")
                    .font(Theme.F.inboxAction)
                    .lineLimit(1)
                if l.paste {
                    Text("Then paste the code the page shows").font(Theme.F.inboxMeta).foregroundStyle(Theme.text2)
                    PasteCodeField(id: l.id).padding(.top, 8)
                } else {
                    Text(l.code).font(Theme.F.inboxActionMono).foregroundStyle(Theme.text2)
                        .textSelection(.enabled)
                }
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
        .listRowInsets(EdgeInsets())
        .alignmentGuide(.listRowSeparatorLeading) { _ in 18 }
        .accessibilityIdentifier("inbox-row")
    }
}

/// One Inbox row: project and thread with the age, the action (monospaced for commands), what it does.
struct InboxRow: View {
    let approval: ApprovalVm

    var body: some View {
        let a = approval
        VStack(alignment: .leading, spacing: Theme.mac ? 2 : 3) {
            HStack(spacing: 8) {
                Text([a.projectName, a.threadWord].filter { !$0.isEmpty }.joined(separator: " · "))
                    .lineLimit(1)
                Spacer(minLength: 4)
                Text(Fmt.age(a.createdMs))
            }
            .font(Theme.F.inboxMeta)
            .foregroundStyle(Theme.text2)
            Text(a.actionText)
                .font(a.isMono ? Theme.F.inboxActionMono : Theme.F.inboxAction)
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .padding(.vertical, a.isMono ? 2 : 0)
            if !a.consequence.isEmpty {
                Text(a.consequence).font(Theme.F.inboxMeta).foregroundStyle(Theme.text2).lineLimit(1)
            }
        }
        .padding(.horizontal, Theme.mac ? 12 : 18)
        .padding(.top, Theme.mac ? 10 : 14)
        .padding(.bottom, Theme.mac ? 11 : 15)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("inbox-row")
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
