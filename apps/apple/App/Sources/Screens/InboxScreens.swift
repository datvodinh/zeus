import ClientKit
import CoreFFI
import SwiftUI

/// Approvals held for 5 s so Undo can take them back before they're sent, and the rows you just decided, kept in
/// place as a result line until 5 s pass with no touch, then collapsed together.
@MainActor
@Observable
final class Held {
    static let shared = Held()
    struct Settled {
        let approval: ApprovalVm
        let word: String
    }

    private(set) var ids: Set<String> = []
    private(set) var settled: [String: Settled] = [:]
    @ObservationIgnored private var tasks: [String: Task<Void, Never>] = [:]
    @ObservationIgnored private var collapse: Task<Void, Never>?

    func approve(_ list: [ApprovalVm], model: AppModel, label: String = "Approved") {
        for a in list {
            ids.insert(a.id)
            settled[a.id] = Settled(approval: a, word: "Approved")
            tasks[a.id] = Task { [weak self] in
                try? await Task.sleep(for: .seconds(5))
                guard !Task.isCancelled else { return }
                await Held.send(a.id, model: model)
                self?.ids.remove(a.id)
            }
        }
        model.haptic(.success)
        touch()
        let taken = list.map(\.id)
        model.show(label, action: "Undo") { [weak self] in self?.undo(taken) }
    }

    func undo(_ list: [String]) {
        for id in list {
            tasks[id]?.cancel()
            tasks[id] = nil
            ids.remove(id)
            settled[id] = nil
        }
    }

    func denied(_ a: ApprovalVm) {
        settled[a.id] = Settled(approval: a, word: "Denied")
        touch()
    }

    /// Restarts the 5 s after which decided rows collapse.
    func touch() {
        guard !settled.isEmpty else { return }
        collapse?.cancel()
        collapse = Task { [weak self] in
            try? await Task.sleep(for: .seconds(5))
            guard !Task.isCancelled, let self else { return }
            withAnimation(.snappy(duration: 0.3)) { self.settled = [:] }
        }
    }
}

extension Held {
    /// Sends one approval. If the broker refuses or doesn't answer, the row comes back and the toast offers Retry.
    static func send(_ id: String, model: AppModel) async {
        guard let client = model.client else { return }
        do {
            try await client.send(.approvalResolve(.with {
                $0.id = id
                $0.decision = "allow"
                $0.scope = "once"
            }))
        } catch {
            model.failed("Couldn\u{2019}t approve") { Task { await Held.send(id, model: model) } }
        }
    }
}

/// Approve and Deny wherever they show: a production approval asks for Face ID first (unless Account says not to),
/// and a node write always does.
@MainActor
enum Decide {
    static func faceID(_ a: ApprovalVm, model: AppModel) -> Bool {
        a.env == "prod" && (model.settings?.approveProdWith != "hold" || (a.isNode && a.write))
    }

    /// Returns the Face ID error, or nil once approved.
    @discardableResult
    static func approve(_ a: ApprovalVm, model: AppModel) async -> String? {
        if faceID(a, model: model) {
            do {
                try await Passkeys.stepUp(model: model)
            } catch {
                return error.localizedDescription
            }
        }
        Held.shared.approve([a], model: model)
        return nil
    }

    @discardableResult
    static func deny(_ a: ApprovalVm, model: AppModel) async -> Bool {
        guard let client = model.client else { return false }
        do {
            try await client.send(.approvalResolve(.with { $0.id = a.id; $0.decision = "deny"; $0.scope = "once" }))
            model.haptic(.deny)
            Held.shared.denied(a)
            return true
        } catch {
            model.failed("Couldn\u{2019}t deny") { Task { await deny(a, model: model) } }
            return false
        }
    }
}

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
                #if os(iOS)
                Loading(ready: inbox.loaded, failed: client.loadFailure("Inbox", loaded: inbox.loaded, model: model)) {
                    if ordered.isEmpty, inbox.logins.isEmpty, query.isEmpty {
                        StateView(scene: .inbox, title: "Nothing needs you")
                    } else if ordered.isEmpty, inbox.logins.isEmpty {
                        StateView(scene: .search, title: "No results for \u{201C}\(query)\u{201D}")
                    } else {
                        phoneList(inbox: inbox, prod: prod, staging: staging, messages: messages, dev: dev)
                    }
                } skeleton: {
                    InboxSkeleton()
                }
                .screen()
                #endif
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
        .connectionUnderBar()
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
        .onChange(of: nav.path) { _, p in
            if case .approval(let id)? = p.last, !nav.compact {
                selected = id
                nav.path = []
            }
        }
    }

    #if os(iOS)
    private func phoneList(inbox: InboxView, prod: [ApprovalVm], staging: [ApprovalVm], messages: [ApprovalVm],
                           dev: [ApprovalVm]) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                phoneSection("Production", prod)
                phoneSection("Staging", staging)
                if !inbox.logins.isEmpty {
                    Group2(head: "Sign-ins") {
                        ForEach(Array(inbox.logins.enumerated()), id: \.element.id) { i, l in
                            if i > 0 { Sep() }
                            login(l)
                        }
                    }
                }
                phoneSection("Messages", messages)
                phoneSection("Dev", dev, approveAll: true)
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 4)
            .padding(.bottom, 140)
            .animation(.snappy(duration: 0.3), value: Held.shared.settled.keys.sorted())
        }
        .screen()
        .region("inbox-list")
        .simultaneousGesture(TapGesture().onEnded { Held.shared.touch() })
        .refreshable { await client.refresh([Streams.inbox, Streams.fleet]) }
    }

    @ViewBuilder
    private func phoneSection(_ title: String, _ list: [ApprovalVm], approveAll: Bool = false) -> some View {
        if !list.isEmpty {
            let open = list.filter { Held.shared.settled[$0.id] == nil }
            Group2(head: title, action: approveAll && open.count > 1 ? "Approve All" : nil,
                   perform: { Held.shared.approve(open, model: model, label: "Approved \(open.count)") }) {
                ForEach(Array(list.enumerated()), id: \.element.id) { i, a in
                    if i > 0 { Sep() }
                    InboxCard(approval: a, settled: Held.shared.settled[a.id]?.word)
                }
            }
        }
    }
    #endif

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
                    Button { nav.open(.approval(a.id)) } label: {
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

/// One approval. On iPhone it is a glass sheet: the label line (environment and when it expires), the amount (mono
/// 44) or the action, what it does, the command or facts in a code block, Thread and Machine, then Deny and Approve at
/// 50 pt. Production adds Face ID to Approve; Dev adds a quiet "Always Allow in <project>" under the buttons.
struct ApprovalScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.inSheet) private var inSheet
    let id: String
    var onDone: ((String) -> Void)?
    /// In a sheet: the height the content needs, so the sheet fits it.
    var onHeight: ((CGFloat) -> Void)?
    @State private var error = ""
    @State private var rule = false
    @State private var contentHeight: CGFloat = 0
    @State private var barHeight: CGFloat = 0

    /// iPad and Mac: the buttons sit under the detail in one row; iPhone pins them to the bottom.
    private var wide: Bool { Theme.mac || !nav.compact }

    var body: some View {
        let inbox = client.inbox()
        let settled = Held.shared.settled[id]?.approval
        Group {
            if let a = inbox.pending.first(where: { $0.id == id }) ?? settled ?? inbox.decided.first(where: { $0.id == id }) {
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        if a.action == "peer_message" { message(a) } else { detail(a) }
                        if wide { bar(a).offlineDimmed().padding(.top, 20) }
                    }
                    .frame(maxWidth: wide ? 520 : .infinity, alignment: .leading)
                    .padding(.horizontal, wide ? 0 : 20)
                    .frame(maxWidth: .infinity)
                    .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { contentHeight = $0; fit() }
                }
                .scrollContentBackground(.hidden)
                .scrollBounceBehavior(.basedOnSize)
                .safeAreaBar(edge: .bottom, spacing: 0) {
                    if !wide {
                        VStack(spacing: 14) {
                            bar(a).offlineDimmed()
                            quiet(a)
                        }
                        .padding(.horizontal, 20)
                        .padding(.bottom, 12)
                        .padding(.top, inSheet ? 22 : 8)
                        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { barHeight = $0; fit() }
                    }
                }
                .sheet(isPresented: $rule) {
                    RuleSheet(approval: a) {
                        rule = false
                        model.show("Approved")
                        done(a.id)
                    }
                }
            } else if let l = inbox.logins.first(where: { $0.id == id }) {
                LoginDetail(login: l)
            } else {
                EmptyState(title: inbox.loaded ? "This was decided" : "")
            }
        }
        .background((inSheet ? Color.clear : Theme.bg).ignoresSafeArea())
        .inlineTitle()
        .connectionUnderBar(!inSheet)
        .region("approval-detail")
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }

    private func fit() {
        if contentHeight > 0, barHeight > 0 { onHeight?(contentHeight + barHeight) }
    }

    private func done(_ aid: String) {
        if let onDone { onDone(aid) } else if nav.compact { nav.back() }
    }

    /// The label line: the environment and the project (or what kind of ask), and the time it expires in mono.
    private func labelLine(_ text: String, _ a: ApprovalVm) -> some View {
        HStack(spacing: 6) {
            Text(text).lineLimit(1)
            Spacer(minLength: 8)
            if a.expiresMs > 0, a.status == "pending" {
                Text("Expires \(Text(Fmt.clock(a.expiresMs)).font(Theme.mono(13.5, .medium)))")
            }
        }
        .font(.scaled(size: 13.5, weight: .semibold))
        .foregroundStyle(Theme.text2)
        .accessibilityIdentifier("approval-label")
    }

    private func codeBlock(_ lines: [Text]) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            ForEach(Array(lines.enumerated()), id: \.offset) { _, l in l }
        }
        .font(Theme.mono(13.5))
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(Theme.bg3))
        .textSelection(.enabled)
    }

    @ViewBuilder
    private func detail(_ a: ApprovalVm) -> some View {
        let kind = a.action == "schedule" ? "New schedule" : a.isNode ? a.nodeName : a.action == "pair" ? "New machine"
            : a.projectName.isEmpty ? "Approval" : a.projectName
        let label = "\(a.env == "prod" ? "Production" : Fmt.env(a.env.isEmpty ? "dev" : a.env)) \u{00B7} \(kind)"
        let machineName = client.fleet().machines.first { $0.id == a.machine }?.name ?? a.machine
        let what = a.isNode ? (a.write ? "Write" : "Read") : (a.amount != nil ? a.actionText : a.consequence)
        VStack(alignment: .leading, spacing: 0) {
            if inSheet { ConnectionCapsule().frame(maxWidth: .infinity).padding(.top, 14) }
            labelLine(label, a).padding(.top, wide ? 40 : 18)
            if let amount = a.amount {
                Text(amount)
                    .font(Theme.F.amount)
                    .tracking(-2.2)
                    .monospacedDigit()
                    .padding(.top, 10)
                    .accessibilityIdentifier("approval-action")
            } else if !a.isMono {
                Text(a.actionText)
                    .font(.scaled(size: 28, weight: .semibold))
                    .textSelection(.enabled)
                    .padding(.top, 10)
                    .accessibilityIdentifier("approval-action")
            }
            if !what.isEmpty, a.amount != nil || !a.isMono {
                Text(what).font(.scaled(size: 17)).foregroundStyle(Theme.text2).padding(.top, 6)
            }
            if a.isMono, a.amount == nil {
                if !a.consequence.isEmpty {
                    Text(a.consequence).font(.scaled(size: 28, weight: .semibold)).padding(.top, 10)
                }
                codeBlock([Text(a.actionText).foregroundStyle(Theme.text)])
                    .padding(.top, 14)
                    .accessibilityIdentifier("approval-action")
            }
            let facts = a.factLines
            if !facts.isEmpty {
                let w = max(8, (facts.map(\.key.count).max() ?? 0) + 2)
                codeBlock(facts.map { f in
                    Text("\(Text(verbatim: f.key.padding(toLength: w, withPad: " ", startingAt: 0)).foregroundStyle(Theme.text2))\(Text(verbatim: f.value).foregroundStyle(Theme.text))")
                })
                .padding(.top, 14)
                .accessibilityIdentifier("facts")
            }
            if !a.thread.isEmpty || !a.machine.isEmpty {
                Group2 {
                    if !a.thread.isEmpty {
                        Cell("Thread", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
                            .accessibilityIdentifier("approval-thread")
                    }
                    if !a.machine.isEmpty {
                        if !a.thread.isEmpty { Sep() }
                        Cell("Machine", value: machineName)
                    }
                }
                .environment(\.groupFill, Theme.bg3)
                .padding(.top, 18)
            }
            if !error.isEmpty {
                Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote).padding(.top, 12)
                    .accessibilityIdentifier("approve-error")
            }
            if wide { quiet(a).padding(.top, 18) }
        }
    }

    private func offerWhy(_ a: ApprovalVm) -> Bool {
        a.env == "prod" || ["schedule", "pair", "secret", "push_branch"].contains(a.action) || (a.isNode && a.write)
    }

    private func offerRule(_ a: ApprovalVm) -> Bool {
        a.status == "pending" && !Held.shared.ids.contains(a.id) && !offerWhy(a) && a.env != "prod" && a.action != "peer_message"
    }

    /// The quiet text buttons under Deny and Approve: Always Allow for Dev and Staging, Ask Why for the rest.
    @ViewBuilder
    private func quiet(_ a: ApprovalVm) -> some View {
        if a.status == "pending", !Held.shared.ids.contains(a.id), a.action != "peer_message" {
            HStack(spacing: 24) {
                if offerRule(a) {
                    Button("Always Allow in \(a.projectName.isEmpty ? Fmt.env(a.env.isEmpty ? "dev" : a.env) : a.projectName)") { rule = true }
                        .accessibilityIdentifier("always-allow")
                }
                if offerWhy(a), a.env != "prod" {
                    Button("Ask Why") { Task { await askWhy(a) } }.accessibilityIdentifier("ask-why")
                }
            }
            .font(.scaled(size: 15, weight: .medium))
            .foregroundStyle(Theme.text2)
            .buttonStyle(.plain)
            .frame(maxWidth: .infinity)
            .frame(minHeight: 44)
        }
    }

    /// Deny and Approve, 50 pt, side by side; once decided, the result line in their place.
    @ViewBuilder
    private func bar(_ a: ApprovalVm) -> some View {
        let held = Held.shared.ids.contains(a.id)
        if a.status != "pending" || held || Held.shared.settled[a.id] != nil {
            HStack(spacing: 8) {
                Image(systemName: a.status == "denied" || Held.shared.settled[a.id]?.word == "Denied" ? "xmark" : "checkmark")
                Text(held ? "Approved" : a.status == "allowed" ? "Approved\(a.decidedBy.isEmpty ? "" : " by \(a.decidedBy)")"
                     : a.status == "denied" || Held.shared.settled[a.id]?.word == "Denied" ? "Denied" : "Expired")
            }
            .font(Theme.F.name)
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity)
            .frame(height: 50)
            .accessibilityIdentifier("decided")
        } else if a.action == "peer_message" {
            messageButtons(a)
        } else {
            GlassEffectContainer {
                Theme.pair {
                    Button("Deny") { Task { await deny(a) } }
                        .buttonStyle(.pillLarge)
                        .frame(maxWidth: wide ? 140 : .infinity)
                        .accessibilityIdentifier("deny")
                    Button { Task { await approve(a) } } label: {
                        HStack(spacing: 7) {
                            if Decide.faceID(a, model: model) { Image(systemName: "faceid") }
                            Text("Approve")
                        }
                    }
                    .buttonStyle(.approveLarge)
                    .frame(maxWidth: wide ? 240 : .infinity)
                    .keyboardShortcut(.return, modifiers: .command)
                    .accessibilityIdentifier("approve")
                }
                .frame(maxWidth: .infinity, alignment: wide ? .trailing : .center)
            }
        }
    }

    private func approve(_ a: ApprovalVm) async {
        error = ""
        if let e = await Decide.approve(a, model: model) {
            error = e
            return
        }
        done(a.id)
    }

    private func deny(_ a: ApprovalVm) async {
        if await Decide.deny(a, model: model) {
            model.show("Denied")
            done(a.id)
        }
    }

    private func askWhy(_ a: ApprovalVm) async {
        let text = "Why do you need this: \(a.actionText)?"
        if !a.thread.isEmpty {
            if await model.run(.threadSend(.with { $0.thread = a.thread; $0.text = text })) != nil { nav.open(.thread(a.thread)) }
        } else if !a.project.isEmpty {
            if await model.run(.chatSend(.with { $0.project = a.project; $0.text = text })) != nil { nav.select(.chat(a.project)) }
        }
    }

    @ViewBuilder
    private func message(_ a: ApprovalVm) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text("Message \u{00B7} from \(a.fromTitle)").lineLimit(1)
                Spacer(minLength: 8)
                Text(Fmt.age(a.createdMs)).monospacedDigit()
            }
            .font(.scaled(size: 14, weight: .semibold))
            .foregroundStyle(Theme.text2)
            .padding(.top, wide ? 40 : 18)
            Text(a.actionText)
                .font(.scaled(size: 24, weight: .semibold))
                .padding(.top, 10)
                .accessibilityIdentifier("approval-action")
            Text(a.consequence).font(Theme.F.body).foregroundStyle(Theme.text2).padding(.top, 6)
            Text(a.detail)
                .font(Theme.F.body)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 14)
                .padding(.vertical, 12)
                .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(Theme.bg3))
                .textSelection(.enabled)
                .padding(.top, 14)
                .accessibilityIdentifier("message-text")
            Group2 {
                Cell("From", action: { nav.open(.thread(a.fromThread)) }) { Text(a.fromTitle) }
                Sep()
                Cell("To", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
            }
            .environment(\.groupFill, Theme.bg3)
            .padding(.top, 18)
            if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote).padding(.top, 12) }
        }
    }

    @ViewBuilder
    private func messageButtons(_ a: ApprovalVm) -> some View {
        VStack(spacing: 10) {
            GlassEffectContainer {
                Theme.pair {
                    Button("Deny") { decide(a, "deny", "once") }.buttonStyle(.pillLarge).accessibilityIdentifier("deny")
                    Button("Allow") { decide(a, "allow", "once") }.buttonStyle(.approveLarge).accessibilityIdentifier("approve")
                }
            }
            Button("Allow This Conversation") { decide(a, "allow", "conversation") }
                .font(.scaled(size: 15, weight: .medium))
                .foregroundStyle(Theme.text2)
                .buttonStyle(.plain)
                .frame(minHeight: 44)
                .accessibilityIdentifier("allow-conversation")
        }
    }

    private func decide(_ a: ApprovalVm, _ decision: String, _ scope: String) {
        Task {
            guard let client = model.client else { return }
            do {
                try await client.send(.approvalResolve(.with { $0.id = a.id; $0.decision = decision; $0.scope = scope }))
                model.show(decision == "deny" ? "Denied" : "Allowed")
                done(a.id)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

struct LoginDetail: View {
    @Environment(\.openURL) private var openURL
    let login: LoginVm

    var body: some View {
        VStack(spacing: 6) {
            Text(login.machineName).font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text2)
            Text("Sign in to \(Fmt.loginName(login.harness))\(login.paste ? " for every machine" : "")").font(Theme.F.heroWhat).padding(.top, 6)
            if login.paste {
                Text("Open the page, then paste the code it shows").font(Theme.F.sub).foregroundStyle(Theme.text2).padding(.top, 10)
            } else {
                Text(login.code).font(Theme.mono(28, .semibold)).textSelection(.enabled).padding(.top, 10)
            }
            Spacer().frame(height: 24)
            Button("Open") { if let u = URL(string: login.url) { openURL(u) } }
                .buttonStyle(.pillPrimaryLarge)
                .frame(maxWidth: Theme.mac ? 240 : .infinity)
                .accessibilityIdentifier("open-login")
            if login.paste {
                PasteCodeField(id: login.id).padding(.top, 16)
            }
        }
        .padding(.horizontal, Theme.S.ctaSide)
        .padding(.top, Theme.mac ? 64 : 40)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
    }
}

/// Save a rule that approves this kind of action from now on (Dev or Staging only).
struct RuleSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let approval: ApprovalVm
    let onSaved: () -> Void
    @State private var pattern = ""
    @State private var harness = ""
    @State private var env = "dev"
    @State private var days = "30"
    @State private var error = ""

    var body: some View {
        NavigationStack {
            Form {
                TextField("Pattern", text: $pattern)
                    .font(Theme.F.monoBody)
                    .accessibilityIdentifier("rule-pattern")
                Picker("Agent", selection: $harness) {
                    ForEach(Array(Set([approval.harness, "claude-code", "codex", "opencode", "computer-use"])).filter { !$0.isEmpty }.sorted(), id: \.self) {
                        Text(Fmt.harness($0)).tag($0)
                    }
                }
                Picker("Environment", selection: $env) {
                    Text("Dev").tag("dev")
                    Text("Staging").tag("staging")
                }
                Picker("Expires", selection: $days) {
                    Text("In 7 days").tag("7")
                    Text("In 30 days").tag("30")
                    Text("In 90 days").tag("90")
                    Text("Never").tag("0")
                }
                .accessibilityIdentifier("rule-expires")
                if !error.isEmpty { Text(error).foregroundStyle(Theme.danger) }
            }
            .boardForm()
            .navigationTitle("New Rule")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Save and Approve") { Task { await save() } }
                        .disabled(pattern.trimmingCharacters(in: .whitespaces).isEmpty)
                        .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.medium, .large])
        .sheetStyle()
        .onAppear {
            pattern = approval.rulePattern
            harness = approval.harness
            env = approval.env == "staging" ? "staging" : "dev"
        }
    }

    private func save() async {
        guard let client = model.client else { return }
        let d = Int64(days) ?? 0
        do {
            try await client.send(.approvalResolve(.with {
                $0.id = approval.id
                $0.decision = "allow"
                $0.scope = "always"
                $0.rule = .with {
                    $0.pattern = pattern.trimmingCharacters(in: .whitespaces)
                    $0.action = approval.action
                    $0.harness = harness
                    $0.env = env
                    $0.project = approval.project
                    $0.expiresMs = d == 0 ? 0 : Fmt.nowMs() + d * 86_400_000
                }
            }))
            onSaved()
        } catch {
            self.error = error.localizedDescription
        }
    }
}

/// Inbox while it loads cold: section label bars, then grouped rows in their final shape (meta, action, consequence,
/// then the two buttons).
struct InboxSkeleton: View {
    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(0..<2, id: \.self) { g in
                    SkeletonBar(size: .small, width: g == 0 ? 84 : 40)
                        .padding(.leading, 4)
                        .padding(.top, g == 0 ? 6 : 22)
                        .padding(.bottom, 10)
                    VStack(spacing: 0) {
                        ForEach(0..<(g == 0 ? 2 : 1), id: \.self) { r in
                            VStack(alignment: .leading, spacing: 9) {
                                SkeletonBar(size: .small, width: [170, 140][r])
                                SkeletonBar(size: .custom(16), width: [150, 190][r])
                                SkeletonBar(size: .small, width: [120, 96][r])
                                HStack(spacing: 10) {
                                    SkeletonBlock(radius: 18).frame(height: 36)
                                    SkeletonBlock(radius: 18).frame(height: 36)
                                }
                                .padding(.top, 6)
                            }
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.horizontal, 16)
                            .padding(.vertical, 14)
                            if r < (g == 0 ? 1 : 0) { Rectangle().fill(Theme.sep).frame(height: 0.5).padding(.leading, 16) }
                        }
                    }
                    .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(Theme.bg2))
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, Theme.S.edge)
        }
    }
}

/// iPhone: an approval as a glass sheet with its grabber, over whatever you were on.
struct ApprovalSheet: View {
    @Environment(\.dismiss) private var dismiss
    let id: String
    @State private var height: CGFloat = 0

    var body: some View {
        NavigationStack {
            ApprovalScreen(id: id, onDone: { _ in dismiss() }, onHeight: { h in height = ceil(h) })
                #if os(iOS)
                .toolbar(.hidden, for: .navigationBar)
                #endif
        }
        .environment(\.inSheet, true)
        .presentationDetents(height > 0 ? [.height(height)] : [.medium])
        .presentationBackground(Theme.bg2)
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(Theme.R.sheet)
    }
}

/// The code a sign-in page showed, pasted back into that sign-in (Claude's one-time setup).
struct PasteCodeField: View {
    @Environment(Client.self) private var client
    let id: String
    @State private var code = ""
    @State private var busy = false
    @State private var err = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 8) {
                TextField("", text: $code, prompt: Text("Paste the code").foregroundStyle(Theme.text3))
                    .font(Theme.F.monoBody)
                    #if os(iOS)
                    .textInputAutocapitalization(.never)
                    #endif
                    .autocorrectionDisabled()
                    .padding(.horizontal, 12)
                    .frame(height: 40)
                    .background(Theme.field, in: .capsule)
                    .accessibilityIdentifier("login-code")
                Button {
                    Task { await send() }
                } label: {
                    if busy { Spinner(size: 14, line: 1.6) } else { Text("Connect") }
                }
                .buttonStyle(.pillPrimary)
                .disabled(busy || code.trimmingCharacters(in: .whitespaces).isEmpty)
                .accessibilityIdentifier("login-connect")
            }
            if !err.isEmpty { Text(err).font(Theme.F.inboxMeta).foregroundStyle(Theme.danger) }
        }
    }

    private func send() async {
        busy = true
        defer { busy = false }
        do {
            try await client.send(.loginCode(.with { $0.id = id; $0.code = code.trimmingCharacters(in: .whitespacesAndNewlines) }))
            code = ""
            err = ""
        } catch {
            err = error.localizedDescription
        }
    }
}
