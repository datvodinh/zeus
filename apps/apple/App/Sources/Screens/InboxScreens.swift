import ClientKit
import CoreFFI
import SwiftUI

/// Approvals held for a few seconds so Undo can take them back before they're sent.
@MainActor
@Observable
final class Held {
    static let shared = Held()
    private(set) var ids: Set<String> = []
    @ObservationIgnored private var tasks: [String: Task<Void, Never>] = [:]

    func approve(_ list: [String], model: AppModel, label: String = "Approved") {
        for id in list {
            ids.insert(id)
            tasks[id] = Task { [weak self] in
                try? await Task.sleep(for: .seconds(4))
                guard !Task.isCancelled else { return }
                await Held.send(id, model: model)
                self?.ids.remove(id)
            }
        }
        model.haptic(.success)
        model.show(label, action: "Undo") { [weak self] in
            for id in list {
                self?.tasks[id]?.cancel()
                self?.tasks[id] = nil
                self?.ids.remove(id)
            }
        }
    }
}

extension Held {
    /// Sends one approval. If the broker refuses or doesn't answer, the row comes back (it was only hidden) and the
    /// HUD offers Retry with the exact same action.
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
        let pending = inbox.pending
            .filter { !held.contains($0.id) && matches($0) }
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
        .searchable(text: $query)
        .navigationTitle("Inbox")
        .largeTitle()
        .connectionInTitle()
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
        List {
            section("Production", prod)
            section("Staging", staging)
            if !inbox.logins.isEmpty {
                Section {
                    ForEach(inbox.logins) { login($0) }
                } header: {
                    head("Sign In")
                }
                .listRowBackground(Theme.bg2)
            }
            section("Messages", messages)
            section("Dev", dev, approveAll: true)
        }
        .listStyle(.insetGrouped)
        .listSectionSpacing(14)
        .environment(\.defaultMinListRowHeight, 44)
        .screen()
        .region("inbox-list")
        .refreshable { await client.refresh([Streams.inbox, Streams.fleet]) }
    }
    #endif

    private func head(_ title: String, approveAll ids: [String]? = nil) -> some View {
        HStack(alignment: .firstTextBaseline) {
            Text(title).font(Theme.F.sectionTitle).foregroundStyle(Theme.mac ? Theme.text2 : Theme.text)
            Spacer()
            if let ids {
                Button("Approve All") { Held.shared.approve(ids, model: model, label: "Approved \(ids.count)") }
                    .font(.system(size: Theme.mac ? 13 : 17, weight: Theme.mac ? .medium : .regular))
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
    private func section(_ title: String, _ list: [ApprovalVm], approveAll: Bool = false) -> some View {
        if !list.isEmpty {
            Section {
                ForEach(list) { row($0) }
            } header: {
                head(title, approveAll: approveAll ? list.map(\.id) : nil)
            }
            .listRowBackground(Theme.bg2)
            .listRowSeparatorTint(Theme.sep)
            .listRowInsets(EdgeInsets())
        }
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

    @ViewBuilder
    private func row(_ a: ApprovalVm) -> some View {
        let r = InboxRow(approval: a)
            .contentShape(Rectangle())
            .onTapGesture { nav.open(.approval(a.id)) }
            .alignmentGuide(.listRowSeparatorLeading) { _ in 18 }
        if a.needsDetail || a.action == "peer_message" || a.env == "prod" || client.connection != .open {
            r
        } else {
            r.swipeActions(edge: .leading, allowsFullSwipe: true) {
                Button("Approve") { Held.shared.approve([a.id], model: model) }.tint(Color.white)
            }
            .swipeActions(edge: .trailing) {
                Button("Deny") { Task { await Self.deny(a.id, model: model) } }
                    .tint(Theme.danger)
            }
        }
    }

    static func deny(_ id: String, model: AppModel) async {
        guard let client = model.client else { return }
        do {
            try await client.send(.approvalResolve(.with { $0.id = id; $0.decision = "deny"; $0.scope = "once" }))
            model.haptic(.deny)
            model.show("Denied")
        } catch {
            model.failed("Couldn\u{2019}t deny") { Task { await deny(id, model: model) } }
        }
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
                .buttonStyle(.pill)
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

/// One approval: the exact action as the hero, its facts, then Approve (Hold to Approve with the passkey for
/// production), Deny, Ask Why or Always Allow with a rule.
struct ApprovalScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    var onDone: ((String) -> Void)?
    @State private var error = ""
    @State private var rule = false

    /// iPad and Mac: the buttons sit under the detail in one row; iPhone pins them to the bottom.
    private var wide: Bool { Theme.mac || !nav.compact }

    var body: some View {
        let inbox = client.inbox()
        Group {
            if let a = inbox.pending.first(where: { $0.id == id }) ?? inbox.decided.first(where: { $0.id == id }) {
                ScrollView {
                    VStack(spacing: 0) {
                        if a.action == "peer_message" { message(a) } else { detail(a) }
                        if wide { bar(a).offlineDimmed().padding(.top, 4) }
                    }
                    .frame(maxWidth: wide ? 520 : .infinity)
                    .padding(.horizontal, wide ? 0 : Theme.S.edge)
                    .frame(maxWidth: .infinity)
                }
                .screen()
                .safeAreaInset(edge: .bottom, spacing: 0) {
                    if !wide { BottomBar { bar(a) }.offlineDimmed() }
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
        .background(Theme.bg.ignoresSafeArea())
        .inlineTitle()
        .connectionUnderBar()
        .region("approval-detail")
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }

    private func done(_ aid: String) {
        if let onDone { onDone(aid) } else if nav.compact { nav.back() }
    }

    /// The centered hero: environment label, the amount or command, what it does, where it came from.
    private func hero(label: String, amount: String?, action: String, mono: Bool, what: String, meta: String) -> some View {
        VStack(spacing: 6) {
            Text(label.uppercased())
                .font(Theme.F.heroLabel)
                .tracking(0.8)
                .foregroundStyle(Theme.text2)
            if let amount {
                Text(amount)
                    .font(Theme.F.heroAmount)
                    .tracking(-2)
                    .padding(.top, 4)
                    .accessibilityIdentifier("approval-action")
            } else {
                Text(action)
                    .font(mono ? Theme.F.heroCommand : .system(size: Theme.mac ? 28 : 24, weight: .semibold))
                    .multilineTextAlignment(.center)
                    .textSelection(.enabled)
                    .padding(.top, 6)
                    .padding(.bottom, 2)
                    .accessibilityIdentifier("approval-action")
            }
            if !what.isEmpty {
                Text(what).font(Theme.F.heroWhat).multilineTextAlignment(.center)
            }
            Text(meta).font(Theme.F.heroMeta).foregroundStyle(Theme.text2).multilineTextAlignment(.center).padding(.top, 6)
        }
        .frame(maxWidth: .infinity)
        .padding(.top, Theme.mac ? 64 : 26)
        .padding(.bottom, Theme.mac ? 34 : 30)
        .padding(.horizontal, 8)
    }

    @ViewBuilder
    private func detail(_ a: ApprovalVm) -> some View {
        let label = (Fmt.envLong[a.env] ?? a.env) + (a.action == "schedule" ? " · New schedule" : a.isNode ? " · \(a.nodeName)" : "")
        let meta = [a.projectName, a.action == "schedule" ? (a.harness.isEmpty ? "Coordinator" : Fmt.harness(a.harness)) : a.threadTitle,
                    Fmt.age(a.createdMs)].filter { !$0.isEmpty }.joined(separator: " · ")
        let machineName = client.fleet().machines.first { $0.id == a.machine }?.name ?? a.machine
        let what = a.isNode ? (a.write ? "Write" : "Read") : (a.amount != nil ? a.actionText : a.consequence)
        VStack(spacing: Theme.mac ? 18 : 22) {
            hero(label: label, amount: a.amount, action: a.actionText, mono: a.isMono, what: what, meta: meta)
                .padding(.bottom, Theme.mac ? -18 : -22)
            let facts = a.factLines
            if !facts.isEmpty {
                let w = max(8, (facts.map(\.key.count).max() ?? 0) + 2)
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(Array(facts.enumerated()), id: \.offset) { _, f in
                        (Text(f.key.padding(toLength: w, withPad: " ", startingAt: 0)).foregroundStyle(Theme.text2)
                         + Text(f.value).foregroundStyle(Theme.text))
                            .font(Theme.F.code)
                            .lineSpacing(Theme.mac ? 7 : 8)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 18)
                .padding(.vertical, 16)
                .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.group))
                .textSelection(.enabled)
                .accessibilityIdentifier("facts")
            }
            if !a.thread.isEmpty {
                Group2 {
                    Cell("Thread", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
                    if !a.machine.isEmpty {
                        Sep()
                        Cell("Machine", value: machineName)
                    }
                }
            }
            if a.status == "pending", !Held.shared.ids.contains(a.id), !offerWhy(a), a.env != "prod" {
                Group2 {
                    Cell("\(a.action == "network" ? "Allow This Host" : "Always Allow") on \(Fmt.env(a.env.isEmpty ? "dev" : a.env))",
                         action: { rule = true })
                        .accessibilityIdentifier("always-allow")
                }
            }
            if !error.isEmpty {
                Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote).accessibilityIdentifier("approve-error")
            }
        }
    }

    private func offerWhy(_ a: ApprovalVm) -> Bool {
        a.env == "prod" || ["schedule", "pair", "secret", "push_branch"].contains(a.action) || (a.isNode && a.write)
    }

    /// The decision buttons: a full-width bottom bar on iPhone and iPad, a row under the detail on the Mac.
    @ViewBuilder
    private func bar(_ a: ApprovalVm) -> some View {
        let held = Held.shared.ids.contains(a.id)
        if a.status != "pending" || held {
            Text(held ? "Approved" : a.status == "allowed" ? "Approved\(a.decidedBy.isEmpty ? "" : " by \(a.decidedBy)")"
                 : a.status == "denied" ? "Denied" : a.status == "pending" ? "" : "Expired")
                .font(Theme.F.sub)
                .foregroundStyle(Theme.text2)
                .frame(maxWidth: .infinity)
                .frame(height: Theme.S.button)
                .accessibilityIdentifier("decided")
        } else if a.action == "peer_message" {
            messageButtons(a)
        } else if wide {
            HStack(spacing: 10) {
                if offerWhy(a) {
                    Button("Ask Why") { Task { await askWhy(a) } }.buttonStyle(.pillLarge).fixedSize().accessibilityIdentifier("ask-why")
                }
                Spacer()
                Button("Deny") { Task { await deny(a) } }
                    .buttonStyle(.pillDestructiveLarge)
                    .frame(width: 110)
                    .accessibilityIdentifier("deny")
                if a.env == "prod" {
                    HoldButton { Task { await approve(a) } }.frame(width: 240)
                } else {
                    Button { Task { await approve(a) } } label: { Text("Approve").frame(width: 200) }
                        .buttonStyle(.pillPrimaryLarge)
                        .keyboardShortcut(.return, modifiers: .command)
                        .accessibilityIdentifier("approve")
                }
            }
            .padding(.top, 8)
        } else if a.env == "prod" {
            HoldButton { Task { await approve(a) } }
            HStack(spacing: 10) {
                Button("Deny") { Task { await deny(a) } }.buttonStyle(.pillDestructiveLarge).accessibilityIdentifier("deny")
                Button("Ask Why") { Task { await askWhy(a) } }.buttonStyle(.pillLarge).accessibilityIdentifier("ask-why")
            }
        } else {
            HStack(spacing: 10) {
                Button("Deny") { Task { await deny(a) } }
                    .buttonStyle(.pillDestructiveLarge)
                    .frame(maxWidth: 120)
                    .accessibilityIdentifier("deny")
                Button("Approve") { Task { await approve(a) } }
                    .buttonStyle(.pillPrimaryLarge)
                    .keyboardShortcut(.return, modifiers: .command)
                    .accessibilityIdentifier("approve")
            }
            if offerWhy(a) {
                Button("Ask Why") { Task { await askWhy(a) } }.buttonStyle(.pillLarge).accessibilityIdentifier("ask-why")
            }
        }
    }

    private func approve(_ a: ApprovalVm) async {
        error = ""
        if a.env == "prod", model.settings?.approveProdWith != "hold" || (a.isNode && a.write) {
            do {
                try await Passkeys.stepUp(model: model)
            } catch {
                self.error = error.localizedDescription
                return
            }
        }
        Held.shared.approve([a.id], model: model)
        done(a.id)
    }

    private func deny(_ a: ApprovalVm) async {
        guard let client = model.client else { return }
        do {
            try await client.send(.approvalResolve(.with { $0.id = a.id; $0.decision = "deny"; $0.scope = "once" }))
            model.haptic(.deny)
            model.show("Denied")
            done(a.id)
        } catch {
            model.failed("Couldn\u{2019}t deny") { Task { await deny(a) } }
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
        VStack(spacing: Theme.mac ? 18 : 22) {
            hero(label: "Message", amount: nil, action: a.actionText, mono: false, what: a.consequence,
                 meta: [a.projectName, "from \(a.fromTitle)", Fmt.age(a.createdMs)].filter { !$0.isEmpty }.joined(separator: " · "))
                .padding(.bottom, Theme.mac ? -18 : -22)
            Text(a.detail)
                .font(Theme.F.body)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 18)
                .padding(.vertical, 16)
                .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.group))
                .textSelection(.enabled)
                .accessibilityIdentifier("message-text")
            Group2 {
                Cell("From", action: { nav.open(.thread(a.fromThread)) }) { Text(a.fromTitle) }
                Sep()
                Cell("To", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
            }
            if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote) }
        }
    }

    @ViewBuilder
    private func messageButtons(_ a: ApprovalVm) -> some View {
        HStack(spacing: 10) {
            Button("Deny") { decide(a, "deny", "once") }.buttonStyle(.pillDestructiveLarge).accessibilityIdentifier("deny")
            Button("Allow") { decide(a, "allow", "once") }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("approve")
        }
        Button("Allow This Conversation") { decide(a, "allow", "conversation") }
            .buttonStyle(.pillLarge)
            .accessibilityIdentifier("allow-conversation")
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
            Text(login.machineName.uppercased()).font(Theme.F.heroLabel).tracking(0.8).foregroundStyle(Theme.text2)
            Text("Sign in to \(Fmt.loginName(login.harness))").font(Theme.F.heroWhat).padding(.top, 6)
            Text(login.code).font(Theme.F.heroCommand).textSelection(.enabled).padding(.top, 10)
            Spacer().frame(height: 24)
            Button("Open") { if let u = URL(string: login.url) { openURL(u) } }
                .buttonStyle(.pillPrimaryLarge)
                .frame(maxWidth: Theme.mac ? 240 : .infinity)
                .accessibilityIdentifier("open-login")
        }
        .padding(.horizontal, Theme.S.ctaSide)
        .padding(.top, Theme.mac ? 64 : 40)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
        .background(Theme.bg.ignoresSafeArea())
    }
}

/// Press and hold for a production approval: a white capsule that darkens from the left while held.
struct HoldButton: View {
    let onConfirm: () -> Void
    @State private var progress: CGFloat = 0
    @State private var holding = false

    var body: some View {
        ZStack(alignment: .leading) {
            Capsule().fill(Color.white)
            GeometryReader { g in
                Rectangle().fill(Color.black.opacity(0.14)).frame(width: g.size.width * progress)
            }
            Text(holding ? "Keep Holding" : "Hold to Approve")
                .font(Theme.F.button)
                .foregroundStyle(Color.black)
                .frame(maxWidth: .infinity)
        }
        .frame(height: Theme.S.button)
        .clipShape(Capsule())
        .contentShape(Capsule())
        .onLongPressGesture(minimumDuration: 1.2, maximumDistance: 40) {
            holding = false
            onConfirm()
        } onPressingChanged: { pressing in
            holding = pressing
            withAnimation(pressing ? .linear(duration: 1.2) : .easeOut(duration: 0.2)) { progress = pressing ? 1 : 0 }
        }
        .accessibilityAddTraits(.isButton)
        .accessibilityAction { onConfirm() }
        .accessibilityIdentifier("hold-approve")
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

/// Inbox while it loads cold: section header bars, then grouped rows of three bars (meta, action, consequence).
struct InboxSkeleton: View {
    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(0..<2, id: \.self) { g in
                    SkeletonBar(size: .title, width: g == 0 ? 110 : 76)
                        .padding(.leading, 4)
                        .padding(.top, g == 0 ? 10 : 24)
                        .padding(.bottom, 10)
                    VStack(spacing: 0) {
                        ForEach(0..<(g == 0 ? 3 : 2), id: \.self) { r in
                            VStack(alignment: .leading, spacing: 9) {
                                SkeletonBar(size: .small, width: [170, 140, 190][r])
                                SkeletonBar(size: .custom(14), width: [150, 190, 120][r])
                                SkeletonBar(size: .small, width: [120, 96, 140][r])
                            }
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.horizontal, 18)
                            .frame(height: 100)
                            if r < (g == 0 ? 2 : 1) { Rectangle().fill(Theme.sep).frame(height: 0.5).padding(.leading, 18) }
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
