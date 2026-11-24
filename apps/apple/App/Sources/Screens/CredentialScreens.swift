import ClientKit
import SwiftUI

typealias Credential = Protocol_V1_CredentialInfo

let kindName = [
    "claude_token": "Claude subscription", "github_token": "GitHub", "api_key": "API key", "env_var": "Environment variable",
    "ssh_key": "SSH key", "login": "Login", "secret": "Secret",
]

extension Credential {
    var key: String { "\(kind):\(name):\(env)" }

    func liveLeases(_ now: Int64 = Fmt.nowMs()) -> [Protocol_V1_LeaseInfo] { leases.filter { $0.expiresMs > now } }
}

private let leaseLengths: [(Int32, String)] = [(900, "15 min"), (3600, "1 hour"), (14400, "4 hours"), (86400, "1 day")]

private func lengthLabel(_ s: Int32) -> String {
    leaseLengths.first { $0.0 == s }?.1 ?? (s > 0 ? "\(Int((Double(s) / 60).rounded())) min" : "1 hour")
}

/// A labelled bar: a lease's time left, a subscription's usage.
struct Meter: View {
    let label: String
    let value: String
    let pct: Double

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack {
                Text(label)
                Spacer()
                Text(value).foregroundStyle(Theme.text2)
            }
            GeometryReader { g in
                ZStack(alignment: .leading) {
                    Capsule().fill(Theme.surface3)
                    Capsule().fill(Theme.text).frame(width: g.size.width * min(1, max(0, pct / 100)))
                }
            }
            .frame(height: 4)
        }
        .padding(.vertical, 4)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("meter")
    }
}

@MainActor
func loadCredentials(_ client: Client) async -> [Credential] {
    (try? await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }))?.credentials ?? []
}

@MainActor
func loadAgents(_ client: Client) async -> [Protocol_V1_Agent] {
    (try? await client.call(.agentList(.init()), { if case .agents(let x) = $0 { x } else { nil } }))?.agents ?? []
}

/// Credentials grouped by environment; a list beside the detail on wide screens.
struct CredentialsScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var creds: [Credential] = []
    @State private var query = ""
    @State private var add = false
    @State private var selection: String?

    var body: some View {
        let list = creds.filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
        let groups: [(String, [Credential])] = [
            ("Accounts", list.filter { $0.env.isEmpty }), ("Dev", list.filter { $0.env == "dev" }),
            ("Staging", list.filter { $0.env == "staging" }), ("Prod", list.filter { $0.env == "prod" }),
        ].filter { !$0.1.isEmpty }
        let wide = !nav.compact
        HStack(spacing: 0) {
            List(selection: wide ? $selection : .constant(nil)) {
                ForEach(groups, id: \.0) { g in
                    Section(g.0) {
                        ForEach(g.1, id: \.key) { c in
                            row(c).tag(c.key)
                        }
                    }
                }
            }
            .accessibilityIdentifier("credential-list")
            .frame(maxWidth: wide ? 320 : .infinity)
            if wide {
                if let cur = list.first(where: { $0.key == selection }) ?? list.first {
                    CredentialDetail(c: cur) { await reload() }
                        .frame(maxWidth: .infinity)
                } else {
                    Spacer()
                }
            }
        }
        .navigationTitle("Credentials")
        .searchable(text: $query)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button { add = true } label: { Label("Add Credential", systemImage: "plus") }
                    .accessibilityIdentifier("add-credential")
            }
        }
        .sheet(isPresented: $add) {
            AddCredentialSheet { k in
                add = false
                Task {
                    await reload()
                    if wide { selection = k } else { nav.open(.credential(k)) }
                }
            }
        }
        .task { await reload() }
    }

    @ViewBuilder
    private func row(_ c: Credential) -> some View {
        let live = c.liveLeases().count
        let label = VStack(alignment: .leading, spacing: 2) {
            Text(c.name).font(.system(.callout, design: .monospaced).weight(.semibold))
            Text("\(kindName[c.kind] ?? c.kind) · \(live > 0 ? "Leased to \(live)" : "Not in use")")
                .font(.caption).foregroundStyle(Theme.text2)
        }
        .accessibilityIdentifier("credential-row")
        if nav.compact {
            Button { nav.open(.credential(c.key)) } label: { label.frame(maxWidth: .infinity, alignment: .leading) }
                .foregroundStyle(Theme.text)
        } else {
            label
        }
    }

    private func reload() async { creds = await loadCredentials(client) }
}

struct CredentialDetailScreen: View {
    @Environment(Client.self) private var client
    let key: String
    @State private var creds: [Credential]?

    var body: some View {
        Group {
            if let c = creds?.first(where: { $0.key == key }) {
                CredentialDetail(c: c) { await reload() }
            } else if creds != nil {
                EmptyState(title: "")
            } else {
                ProgressView()
            }
        }
        .navigationTitle(creds?.first(where: { $0.key == key })?.name ?? "")
        .task { await reload() }
    }

    private func reload() async { creds = await loadCredentials(client) }
}

struct CredentialDetail: View {
    @Environment(AppModel.self) private var model
    let c: Credential
    let changed: () async -> Void
    @State private var edit = false

    var body: some View {
        TimelineView(.periodic(from: .now, by: 30)) { _ in
            let now = Fmt.nowMs()
            let leases = c.liveLeases(now)
            Form {
                Section {
                    HStack(alignment: .firstTextBaseline) {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(c.name).font(.system(.title3, design: .monospaced).weight(.semibold))
                            Text(([kindName[c.kind] ?? c.kind, Fmt.envWord[c.env] ?? ""].filter { !$0.isEmpty }.joined(separator: " · "))
                                + (c.hint.isEmpty ? "" : " · ••••\(c.hint)"))
                                .font(.caption).foregroundStyle(Theme.text2)
                        }
                        Spacer()
                        if !leases.isEmpty {
                            Button("Revoke All Leases", role: .destructive) { Task { await revoke() } }
                                .buttonStyle(.pill)
                                .accessibilityIdentifier("revoke-all")
                        }
                    }
                }
                Section("Leases Now") {
                    if leases.isEmpty {
                        Text("Not in use")
                    } else {
                        ForEach(leases, id: \.run) { l in
                            let total = max(1, Double(l.expiresMs - l.issuedMs))
                            Meter(label: [l.machineName, Fmt.harness(l.harness), l.threadTitle].filter { !$0.isEmpty }.joined(separator: " · "),
                                  value: Fmt.minutesLeft(l.expiresMs, now: now), pct: Double(l.expiresMs - now) / total * 100)
                        }
                    }
                }
                .accessibilityIdentifier("leases")
                Section("Who Can Use It") {
                    Button { edit = true } label: { LabeledContent("Computers", value: c.machines.isEmpty ? "All" : c.machines.joined(separator: ", ")) }
                        .accessibilityIdentifier("scope-machines")
                    Button { edit = true } label: {
                        LabeledContent("Agents", value: c.agents.isEmpty ? "All" : c.agents.map(Fmt.harness).joined(separator: ", "))
                    }
                    Button { edit = true } label: { LabeledContent("Lease Length", value: lengthLabel(c.leaseS)) }
                    Toggle("Ask Each Time", isOn: Binding(get: { c.askEachTime }, set: { v in
                        Task { await save(machines: c.machines, agents: c.agents, leaseS: c.leaseS, ask: v) }
                    }))
                }
                .foregroundStyle(Theme.text)
            }
            .formStyle(.grouped)
        }
        .accessibilityIdentifier("credential-detail")
        .sheet(isPresented: $edit) {
            ScopeSheet(title: c.name, scope: Scope(machines: c.machines, agents: c.agents, leaseS: c.leaseS, ask: c.askEachTime)) { s in
                edit = false
                Task { await save(machines: s.machines, agents: s.agents, leaseS: s.leaseS, ask: s.ask) }
            }
        }
    }

    private func revoke() async {
        if await model.run(.credentialRevoke(.with { $0.kind = c.kind; $0.name = c.name; $0.env = c.env })) != nil {
            model.show("Leases revoked")
            await changed()
        }
    }

    private func save(machines: [String], agents: [String], leaseS: Int32, ask: Bool) async {
        let req = Protocol_V1_CredentialSet.with {
            $0.kind = c.kind
            $0.name = c.name
            $0.env = c.env
            $0.provider = c.provider
            $0.machines = machines
            $0.agents = agents
            $0.leaseS = leaseS
            $0.askEachTime = ask
        }
        if await model.run(.credentialSet(req)) != nil { await changed() }
    }
}

struct Scope: Equatable {
    var machines: [String] = []
    var agents: [String] = []
    var leaseS: Int32 = 3600
    var ask = false
}

/// Computers and agents that can lease a credential (empty = all), lease length, ask each time.
struct ScopeFields: View {
    @Environment(Client.self) private var client
    @Binding var scope: Scope
    @State private var harnesses: [String] = []

    var body: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        Section("Computers") {
            ForEach(machines, id: \.self) { m in
                Toggle(m, isOn: Binding(get: { scope.machines.isEmpty || scope.machines.contains(m) }, set: { on in
                    scope.machines = toggle(scope.machines.isEmpty ? machines : scope.machines, m, on)
                }))
            }
        }
        Section("Agents") {
            ForEach(harnesses, id: \.self) { h in
                Toggle(Fmt.harness(h), isOn: Binding(get: { scope.agents.isEmpty || scope.agents.contains(h) }, set: { on in
                    scope.agents = toggle(scope.agents.isEmpty ? harnesses : scope.agents, h, on)
                }))
            }
        }
        Section("Lease") {
            Picker("Lease Length", selection: Binding(get: { scope.leaseS == 0 ? 3600 : scope.leaseS }, set: { scope.leaseS = $0 })) {
                ForEach(leaseLengths, id: \.0) { Text($0.1).tag($0.0) }
            }
            Toggle("Ask Each Time", isOn: $scope.ask)
        }
        .task {
                var seen: [String] = []
                for a in await loadAgents(client) where !seen.contains(a.harness) { seen.append(a.harness) }
            harnesses = seen
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func toggle(_ list: [String], _ v: String, _ on: Bool) -> [String] {
        on ? (list.contains(v) ? list : list + [v]) : list.filter { $0 != v }
    }
}

struct ScopeSheet: View {
    @Environment(\.dismiss) private var dismiss
    let title: String
    @State var scope: Scope
    let save: (Scope) -> Void

    var body: some View {
        NavigationStack {
            Form { ScopeFields(scope: $scope) }
                .formStyle(.grouped)
                .navigationTitle(title)
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                    ToolbarItem(placement: .confirmationAction) { Button("Save") { save(scope) } }
                }
        }
        .presentationDetents([.medium, .large])
        .frame(minWidth: 480, minHeight: 420)
    }
}

/// Add a Credential: type and environment, name and value, then who can lease it.
struct AddCredentialSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    var initialKind = "api_key"
    let saved: (String) -> Void
    @State private var step = 0
    @State private var env = "dev"
    @State private var kind = ""
    @State private var name = ""
    @State private var value = ""
    @State private var user = ""
    @State private var show = false
    @State private var scope = Scope()
    @State private var busy = false
    @State private var err = ""

    private let types = [("api_key", "API Key", "key"), ("env_var", "Environment Variable", "terminal"),
                         ("ssh_key", "SSH Key", "lock"), ("login", "Login", "person.2")]

    var body: some View {
        let k = kind.isEmpty ? initialKind : kind
        NavigationStack {
            Form {
                Section { StepDots(count: 3, current: step) }
                    .listRowBackground(Color.clear)
                switch step {
                case 0:
                    Section {
                        Picker("Environment", selection: $env) {
                            Text("Dev").tag("dev")
                            Text("Staging").tag("staging")
                            Text("Prod").tag("prod")
                        }
                        .pickerStyle(.segmented)
                        .accessibilityIdentifier("cred-env")
                    }
                    Section("Type") {
                        ForEach(types, id: \.0) { t in
                            Button { kind = t.0 } label: {
                                HStack {
                                    Label(t.1, systemImage: t.2)
                                    Spacer()
                                    if k == t.0 { Image(systemName: "checkmark") }
                                }
                            }
                            .foregroundStyle(Theme.text)
                            .accessibilityIdentifier("type-\(t.0)")
                        }
                    }
                case 1:
                    Section {
                        TextField("Name", text: $name, prompt: Text(k == "api_key" ? "openrouter/api-key" : k == "env_var" ? "GITHUB_TOKEN" : ""))
                            .font(.system(.body, design: .monospaced))
                            .autocorrectionDisabled()
                            .accessibilityIdentifier("cred-name")
                        if k == "login" {
                            TextField("Username", text: $user).autocorrectionDisabled()
                        }
                        if k == "ssh_key" {
                            TextField("Private Key", text: $value, axis: .vertical)
                                .lineLimit(6...12)
                                .font(.system(.body, design: .monospaced))
                                .accessibilityIdentifier("cred-value")
                        } else {
                            HStack {
                                Group {
                                    if show { TextField(valueLabel(k), text: $value) } else { SecureField(valueLabel(k), text: $value) }
                                }
                                .font(.system(.body, design: .monospaced))
                                .autocorrectionDisabled()
                                .accessibilityIdentifier("cred-value")
                                Button { show.toggle() } label: { Image(systemName: show ? "eye.slash" : "eye") }
                                    .buttonStyle(.plain)
                                    .foregroundStyle(Theme.text2)
                                    .accessibilityLabel(show ? "Hide" : "Show")
                            }
                        }
                    }
                default:
                    ScopeFields(scope: $scope)
                }
                if !err.isEmpty {
                    Section { Text(err).foregroundStyle(Theme.danger) }
                }
            }
            .formStyle(.grouped)
            .accessibilityIdentifier("add-credential-sheet")
            .navigationTitle("Add a Credential")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(step > 0 ? "Back" : "Cancel") { if step > 0 { step -= 1 } else { dismiss() } }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(step == 2 ? "Save Credential" : "Continue") {
                        if step == 2 { Task { await save(k) } } else { step += 1 }
                    }
                    .disabled(busy || (step == 1 && (name.trimmingCharacters(in: .whitespaces).isEmpty || value.trimmingCharacters(in: .whitespaces).isEmpty)))
                    .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.large])
        .frame(minWidth: 520, minHeight: 480)
    }

    private func valueLabel(_ k: String) -> String { k == "api_key" ? "Key" : k == "login" ? "Password" : "Value" }

    private func save(_ k: String) async {
        busy = true
        err = ""
        defer { busy = false }
        let n = name.trimmingCharacters(in: .whitespaces)
        let req = Protocol_V1_CredentialSet.with {
            $0.kind = k
            $0.name = n
            $0.env = env
            $0.value = k == "login" ? "\(user)\n\(value)" : value
            $0.machines = scope.machines
            $0.agents = scope.agents
            $0.leaseS = scope.leaseS
            $0.askEachTime = scope.ask
        }
        guard let client = model.client else { return }
        do {
            try await client.send(.credentialSet(req))
            model.show("Credential saved")
            saved("\(k):\(n):\(env)")
        } catch {
            err = error.localizedDescription
        }
    }
}
