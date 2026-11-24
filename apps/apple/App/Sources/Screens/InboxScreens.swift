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
                self?.ids.remove(id)
                await model.run(.approvalResolve(.with {
                    $0.id = id
                    $0.decision = "allow"
                    $0.scope = "once"
                }))
            }
        }
        model.show(label, action: "Undo") { [weak self] in
            for id in list {
                self?.tasks[id]?.cancel()
                self?.tasks[id] = nil
                self?.ids.remove(id)
            }
        }
    }
}

/// Inbox: the only place approvals happen. Groups Production, Staging, Sign In, Messages and Dev.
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
        let list = List(selection: nav.compact ? nil : $selected) {
            if !prod.isEmpty { Section("Production") { ForEach(prod) { row($0) } } }
            if !staging.isEmpty { Section("Staging") { ForEach(staging) { row($0) } } }
            if !inbox.logins.isEmpty {
                Section("Sign In") { ForEach(inbox.logins) { login($0) } }
            }
            if !messages.isEmpty { Section("Messages") { ForEach(messages) { row($0) } } }
            if !dev.isEmpty {
                Section {
                    ForEach(dev) { row($0) }
                } header: {
                    HStack {
                        Text("Dev")
                        Spacer()
                        Button("Approve All") { Held.shared.approve(dev.map(\.id), model: model, label: "Approved \(dev.count)") }
                            .font(.footnote.weight(.semibold))
                            .accessibilityIdentifier("approve-all")
                    }
                }
            }
        }
        .accessibilityIdentifier("inbox-list")
        .searchable(text: $query)
        .navigationTitle("Inbox")
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
        Group {
            if nav.compact {
                list
            } else {
                HStack(spacing: 0) {
                    list.frame(width: 340)
                    Divider()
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
            }
        }
        .onChange(of: nav.path) { _, p in
            if case .approval(let id)? = p.last, !nav.compact {
                selected = id
                nav.path = []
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
            .tag(a.id)
            .contentShape(Rectangle())
            .onTapGesture { if nav.compact { nav.open(.approval(a.id)) } else { selected = a.id } }
        if a.needsDetail || a.action == "peer_message" {
            r
        } else {
            r.swipeActions(edge: .trailing) {
                Button("Approve") { Held.shared.approve([a.id], model: model) }.tint(.green)
            }
            .swipeActions(edge: .leading) {
                Button("Deny") {
                    Task {
                        if await model.run(.approvalResolve(.with { $0.id = a.id; $0.decision = "deny"; $0.scope = "once" })) != nil {
                            model.show("Denied")
                        }
                    }
                }
                .tint(Theme.danger)
            }
        }
    }

    private func login(_ l: LoginVm) -> some View {
        HStack(alignment: .top, spacing: 10) {
            VStack(alignment: .leading, spacing: 3) {
                Text(l.machineName).font(.caption).foregroundStyle(Theme.text2)
                Text("Sign in to \(Fmt.loginName(l.harness))\(l.machine == "coordinator" ? " for the coordinator" : "")")
                    .font(.subheadline.weight(.semibold))
                Text(l.code).font(.system(.callout, design: .monospaced)).foregroundStyle(Theme.text2)
                    .textSelection(.enabled)
            }
            Spacer()
            Button("Open") { if let u = URL(string: l.url) { openURL(u) } }
                .buttonStyle(.pillPrimary)
                .accessibilityIdentifier("open-login")
        }
        .padding(.vertical, 4)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("inbox-row")
    }
}

struct InboxRow: View {
    let approval: ApprovalVm

    var body: some View {
        let a = approval
        VStack(alignment: .leading, spacing: 3) {
            HStack {
                Text([a.projectName, a.threadWord].filter { !$0.isEmpty }.joined(separator: " · "))
                    .font(.caption).foregroundStyle(Theme.text2).lineLimit(1)
                Spacer()
                Text(Fmt.age(a.createdMs)).font(.caption).foregroundStyle(Theme.text3)
            }
            Text(a.actionText)
                .font(a.isMono ? .system(.subheadline, design: .monospaced) : .subheadline.weight(.semibold))
                .lineLimit(2)
            if !a.consequence.isEmpty {
                Text(a.consequence).font(.caption).foregroundStyle(Theme.text2).lineLimit(1)
            }
        }
        .padding(.vertical, 4)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("inbox-row")
    }
}

/// One approval: the exact action, then Approve (Hold to Approve with the passkey for production), Deny, Ask Why or
/// Always Allow with a rule.
struct ApprovalScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    var onDone: ((String) -> Void)?
    @State private var error = ""
    @State private var rule = false

    var body: some View {
        let inbox = client.inbox()
        Group {
            if let a = inbox.pending.first(where: { $0.id == id }) ?? inbox.decided.first(where: { $0.id == id }) {
                ScrollView {
                    if a.action == "peer_message" { message(a) } else { detail(a) }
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
        .accessibilityIdentifier("approval-detail")
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }

    private func done(_ aid: String) {
        if let onDone { onDone(aid) } else if nav.compact { nav.back() }
    }

    @ViewBuilder
    private func detail(_ a: ApprovalVm) -> some View {
        let held = Held.shared.ids.contains(a.id)
        let prod = a.env == "prod"
        let label = (Fmt.envLong[a.env] ?? a.env) + (a.action == "schedule" ? " · New schedule" : a.isNode ? " · \(a.nodeName)" : "")
        let meta = [a.projectName, a.action == "schedule" ? (a.harness.isEmpty ? "Coordinator" : Fmt.harness(a.harness)) : a.threadTitle,
                    Fmt.age(a.createdMs)].filter { !$0.isEmpty }.joined(separator: " · ")
        let machineName = client.fleet().machines.first { $0.id == a.machine }?.name ?? a.machine
        VStack(spacing: 18) {
            VStack(spacing: 10) {
                Text(label.uppercased()).font(.caption.weight(.semibold)).foregroundStyle(Theme.text2).tracking(1)
                if let amount = a.amount {
                    Text(amount).font(.system(size: 44, weight: .bold))
                } else {
                    Text(a.actionText)
                        .font(.system(.title2, design: a.isMono ? .monospaced : .default).weight(.semibold))
                        .multilineTextAlignment(.center)
                        .textSelection(.enabled)
                        .accessibilityIdentifier("approval-action")
                }
                let what = a.isNode ? (a.write ? "Write" : "Read") : a.consequence
                if !what.isEmpty { Text(what).font(.headline) }
                Text(meta).font(.footnote).foregroundStyle(Theme.text2)
            }
            .padding(.top, 30)
            let facts = a.factLines
            if !facts.isEmpty {
                let w = max(10, (facts.map(\.key.count).max() ?? 0) + 2)
                VStack(alignment: .leading, spacing: 2) {
                    ForEach(Array(facts.enumerated()), id: \.offset) { _, f in
                        (Text(f.key.padding(toLength: w, withPad: " ", startingAt: 0)) + Text(f.value).bold())
                            .font(.system(.footnote, design: .monospaced))
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(12)
                .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
                .accessibilityIdentifier("facts")
            }
            if !a.thread.isEmpty {
                Group2 {
                    Cell(label: "Thread", action: { nav.open(.thread(a.thread)) }) {
                        Text(a.threadTitle).foregroundStyle(Theme.text)
                    }
                    if !a.machine.isEmpty {
                        Sep()
                        Cell("Machine", value: machineName)
                    }
                }
            }
            if !error.isEmpty {
                Text(error).foregroundStyle(Theme.danger).font(.footnote).accessibilityIdentifier("approve-error")
            }
            if a.status == "pending", !held {
                buttons(a, prod: prod)
            } else {
                Text(held ? "Approved" : a.status == "allowed" ? "Approved\(a.decidedBy.isEmpty ? "" : " by \(a.decidedBy)")"
                     : a.status == "denied" ? "Denied" : "Expired")
                    .foregroundStyle(Theme.text2)
                    .accessibilityIdentifier("decided")
            }
        }
        .padding(20)
        .frame(maxWidth: 640)
        .frame(maxWidth: .infinity)
    }

    @ViewBuilder
    private func buttons(_ a: ApprovalVm, prod: Bool) -> some View {
        let offerWhy = prod || ["schedule", "pair", "secret", "push_branch"].contains(a.action) || (a.isNode && a.write)
        VStack(spacing: 10) {
            if prod {
                HoldButton { Task { await approve(a) } }
            } else {
                Button { Task { await approve(a) } } label: { Text("Approve").frame(maxWidth: .infinity) }
                    .buttonStyle(.pillPrimaryLarge)
                    .keyboardShortcut(.return, modifiers: .command)
                    .accessibilityIdentifier("approve")
            }
            Button { Task { await deny(a) } } label: { Text("Deny").frame(maxWidth: .infinity) }
                .buttonStyle(.pillDestructiveLarge)
                .accessibilityIdentifier("deny")
            if offerWhy {
                Button { Task { await askWhy(a) } } label: { Text("Ask Why").frame(maxWidth: .infinity) }
                    .buttonStyle(.pillLarge)
                    .accessibilityIdentifier("ask-why")
            } else {
                Button { rule = true } label: {
                    Text("\(a.action == "network" ? "Allow This Host" : "Always Allow") on \(Fmt.env(a.env.isEmpty ? "dev" : a.env))")
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.pillLarge)
                .accessibilityIdentifier("always-allow")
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
            model.show("Denied")
            done(a.id)
        } catch {
            self.error = error.localizedDescription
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
        VStack(spacing: 18) {
            VStack(spacing: 10) {
                Text("MESSAGE").font(.caption.weight(.semibold)).foregroundStyle(Theme.text2).tracking(1)
                Text(a.actionText).font(.title3.weight(.semibold)).multilineTextAlignment(.center)
                Text(a.consequence).font(.headline)
                Text([a.projectName, "from \(a.fromTitle)", Fmt.age(a.createdMs)].filter { !$0.isEmpty }.joined(separator: " · "))
                    .font(.footnote).foregroundStyle(Theme.text2)
            }
            .padding(.top, 30)
            Text(a.detail)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(12)
                .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
                .textSelection(.enabled)
                .accessibilityIdentifier("message-text")
            Group2 {
                Cell(label: "From", action: { nav.open(.thread(a.fromThread)) }) { Text(a.fromTitle).foregroundStyle(Theme.text) }
                Sep()
                Cell(label: "To", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle).foregroundStyle(Theme.text) }
            }
            if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).font(.footnote) }
            if a.status == "pending" {
                VStack(spacing: 10) {
                    Button { decide(a, "allow", "once") } label: { Text("Allow").frame(maxWidth: .infinity) }
                        .buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("approve")
                    Button { decide(a, "deny", "once") } label: { Text("Deny").frame(maxWidth: .infinity) }
                        .buttonStyle(.pillDestructiveLarge).accessibilityIdentifier("deny")
                    Button { decide(a, "allow", "conversation") } label: { Text("Allow This Conversation").frame(maxWidth: .infinity) }
                        .buttonStyle(.pillLarge).accessibilityIdentifier("allow-conversation")
                }
            } else {
                Text(a.status == "allowed" ? "Allowed" : a.status == "denied" ? "Denied" : "Expired")
                    .foregroundStyle(Theme.text2).accessibilityIdentifier("decided")
            }
        }
        .padding(20)
        .frame(maxWidth: 640)
        .frame(maxWidth: .infinity)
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
        VStack(spacing: 16) {
            Text("Sign in to \(Fmt.loginName(login.harness))").font(.title2.weight(.semibold))
            Text(login.machineName).foregroundStyle(Theme.text2)
            Text(login.code).font(.system(.largeTitle, design: .monospaced).weight(.semibold)).textSelection(.enabled)
            Button("Open") { if let u = URL(string: login.url) { openURL(u) } }
                .buttonStyle(.pillPrimaryLarge)
                .accessibilityIdentifier("open-login")
        }
        .padding(30)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

/// Press and hold for a production approval.
struct HoldButton: View {
    let onConfirm: () -> Void
    @State private var progress: CGFloat = 0
    @State private var holding = false

    var body: some View {
        ZStack(alignment: .leading) {
            Capsule().fill(Theme.surface2)
            GeometryReader { g in
                Capsule().fill(Color.white).frame(width: g.size.width * progress)
            }
            Text(holding ? "Keep Holding" : "Hold to Approve")
                .font(.headline)
                .foregroundStyle(progress > 0.5 ? Color.black : Theme.text)
                .frame(maxWidth: .infinity)
        }
        .frame(height: 50)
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
                    .font(.system(.body, design: .monospaced))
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
            .formStyle(.grouped)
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
