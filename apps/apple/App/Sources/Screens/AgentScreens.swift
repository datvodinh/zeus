import ClientKit
import CoreFFI
import SwiftUI

typealias Agent = Protocol_V1_Agent
typealias CoordinatorHost = Protocol_V1_CoordinatorHost

func providerOf(_ h: String, _ model: String = "") -> String {
    ["claude-code": "anthropic", "codex": "openai", "gemini-cli": "google", "grok-build": "xai", "computer-use": "anthropic"][h]
        ?? (model.contains("/") ? String(model.split(separator: "/").first ?? "") : "openrouter")
}

private let harnessList = ["claude-code", "codex", "opencode", "computer-use", "gemini-cli", "grok-build"]
let subscriptionName = ["anthropic": "Claude subscription", "openai": "ChatGPT"]

func modelsFor(_ harness: String) -> [String] {
    if harness == "opencode" { return ["qwen/qwen3-coder", "anthropic/claude-opus-5", "openai/gpt-5"] }
    return Fmt.modelsByProvider[providerOf(harness)] ?? []
}

private func hostWords(_ h: CoordinatorHost) -> String {
    if h.noLogin { return "No login for \(Fmt.model(h.model))" }
    let p = providerOf(h.harness, h.model)
    return "\(Fmt.model(h.model)) · \(h.login == "api_key" ? "API key" : subscriptionName[p] ?? "Subscription")"
}

/// The coordinator's hosts and every agent. iPhone: one page; wide: a list beside the detail.
struct AgentsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var agents: [Agent] = []
    @State private var add = false
    @State private var selection: String? = "coordinator"

    var body: some View {
        Group {
            if nav.compact {
                Form {
                    CoordinatorSections(agents: agents)
                    if !agents.isEmpty {
                        Section("Agents") {
                            ForEach(agents, id: \.id) { a in
                                Button { nav.open(.agent(a.id)) } label: { LabeledContent(Fmt.harness(a.harness), value: Fmt.model(a.model)) }
                                    .foregroundStyle(Theme.text)
                                    .accessibilityIdentifier("agent-row")
                            }
                        }
                        .accessibilityIdentifier("agent-list")
                    }
                }
            } else {
                HStack(spacing: 0) {
                    List(selection: $selection) {
                        VStack(alignment: .leading, spacing: 2) {
                            Text("Coordinator").fontWeight(.semibold)
                            if let h = model.settings?.coordinatorHosts.first {
                                Text("\(Fmt.harness(h.harness)) · \(Fmt.model(h.model))").font(.caption).foregroundStyle(Theme.text2)
                            }
                        }
                        .tag("coordinator")
                        Section("Agents") {
                            ForEach(agents, id: \.id) { a in
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(Fmt.harness(a.harness)).fontWeight(.semibold)
                                    Text(Fmt.model(a.model)).font(.caption).foregroundStyle(Theme.text2)
                                }
                                .tag(a.id)
                                .accessibilityIdentifier("agent-row")
                            }
                        }
                    }
                    .accessibilityIdentifier("agent-list")
                    .frame(width: 280)
                    Group {
                        if let a = agents.first(where: { $0.id == selection }) {
                            AgentDetail(a: a) { agents = await loadAgents(client) }
                        } else {
                            Form { CoordinatorSections(agents: agents) }.formStyle(.grouped)
                        }
                    }
                    .frame(maxWidth: .infinity)
                }
            }
        }
        .navigationTitle("Agents")
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button { add = true } label: { Label("Add Agent", systemImage: "plus") }
                    .accessibilityIdentifier("add-agent")
            }
        }
        .sheet(isPresented: $add) {
            AddAgentSheet { a in
                add = false
                model.show("\(Fmt.harness(a.harness)) added")
                Task {
                    agents = await loadAgents(client)
                    if nav.compact { nav.open(.agent(a.id)) } else { selection = a.id }
                }
            }
        }
        .task { agents = await loadAgents(client) }
    }
}

struct AgentDetailScreen: View {
    @Environment(Client.self) private var client
    let id: String
    @State private var agents: [Agent]?

    var body: some View {
        Group {
            if id == "coordinator" {
                Form { CoordinatorSections(agents: agents ?? []) }.formStyle(.grouped).navigationTitle("Coordinator")
            } else if let a = agents?.first(where: { $0.id == id }) {
                AgentDetail(a: a) { agents = await loadAgents(client) }.navigationTitle(Fmt.harness(a.harness))
            } else if agents != nil {
                EmptyState(title: "")
            } else {
                ProgressView()
            }
        }
        .task { agents = await loadAgents(client) }
    }
}

/// The coordinator's hosts, in failover order, and when to switch between them.
struct CoordinatorSections: View {
    @Environment(AppModel.self) private var model
    let agents: [Agent]
    @State private var sheet: Int?
    @State private var adding = false

    var body: some View {
        if let s = model.settings {
            let hosts = s.coordinatorHosts
            Section("Hosts") {
                ForEach(Array(hosts.enumerated()), id: \.offset) { i, h in
                    Button { sheet = i } label: { LabeledContent(Fmt.harness(h.harness), value: hostWords(h)) }
                        .foregroundStyle(Theme.text)
                        .accessibilityIdentifier("host")
                }
                .onMove { from, to in
                    var next = hosts
                    next.move(fromOffsets: from, toOffset: to)
                    save(s) { $0.coordinatorHosts = next }
                }
                Button("Add Host…") { adding = true }
                    .foregroundStyle(Theme.text)
                    .accessibilityIdentifier("add-host")
            }
            .accessibilityIdentifier("hosts")
            Section {
                Toggle("Switch on Limit or Error", isOn: Binding(get: { s.switchOnLimit }, set: { v in save(s) { $0.switchOnLimit = v } }))
                Toggle("Switch Back After Reset", isOn: Binding(get: { s.switchBackAfterReset }, set: { v in save(s) { $0.switchBackAfterReset = v } }))
            }
            .sheet(isPresented: Binding(get: { sheet != nil || adding }, set: { if !$0 { sheet = nil; adding = false } })) {
                HostSheet(host: sheet.map { hosts[$0] }, canRemove: hosts.count > 1, save: { h in
                    var next = hosts
                    if let i = sheet { next[i] = h } else { next.append(h) }
                    sheet = nil
                    adding = false
                    save(s) { $0.coordinatorHosts = next }
                }, remove: {
                    guard let i = sheet else { return }
                    sheet = nil
                    save(s) { $0.coordinatorHosts = hosts.enumerated().filter { $0.offset != i }.map(\.element) }
                })
            }
        }
    }

    private func save(_ s: AppSettings, _ change: (inout AppSettings) -> Void) {
        var n = s
        change(&n)
        Task { await model.saveSettings(n) }
    }
}

struct HostSheet: View {
    @Environment(\.dismiss) private var dismiss
    let host: CoordinatorHost?
    let canRemove: Bool
    let save: (CoordinatorHost) -> Void
    let remove: () -> Void
    @State private var harness = ""
    @State private var model = ""
    @State private var login = ""

    var body: some View {
        let h = harness.isEmpty ? host?.harness ?? "claude-code" : harness
        let models = modelsFor(h)
        let m = model.isEmpty ? (host?.harness == h ? host?.model : nil) ?? models.first ?? "" : model
        let prov = providerOf(h, m)
        let logins = (h != "opencode" || prov == "openai" ? [("subscription", subscriptionName[prov] ?? "Subscription")] : [])
            + [("api_key", "API key")]
        let l0 = login.isEmpty ? host?.login ?? "subscription" : login
        let l = logins.contains { $0.0 == l0 } ? l0 : "api_key"
        NavigationStack {
            Form {
                Picker("Agent", selection: Binding(get: { h }, set: { harness = $0; model = modelsFor($0).first ?? "" })) {
                    ForEach(["claude-code", "codex", "opencode"], id: \.self) { Text(Fmt.harness($0)).tag($0) }
                }
                Picker("Model", selection: Binding(get: { m }, set: { model = $0 })) {
                    ForEach(Array(Set(models + [m])).filter { !$0.isEmpty }.sorted(), id: \.self) { Text(Fmt.model($0)).tag($0) }
                }
                Picker("Login", selection: Binding(get: { l }, set: { login = $0 })) {
                    ForEach(logins, id: \.0) { Text($0.1).tag($0.0) }
                }
                if host != nil, canRemove {
                    Section { Button("Remove Host", role: .destructive) { remove() } }
                }
            }
            .formStyle(.grouped)
            .navigationTitle(host == nil ? "Add Host" : "Host")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button(host == nil ? "Add Host" : "Save") {
                        save(.with { $0.harness = h; $0.model = m; $0.login = l })
                    }
                }
            }
        }
        .presentationDetents([.medium])
        .frame(minWidth: 440, minHeight: 300)
    }
}

/// One agent: model, login and fallback, machines, threads at once, usage, and what it does on Dev without asking.
struct AgentDetail: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let a: Agent
    let changed: () async -> Void
    @State private var creds: [Credential] = []

    var body: some View {
        let fleet = client.fleet()
        let prov = providerOf(a.harness, a.model)
        let sub = creds.first { $0.kind == "claude_token" }
        let key = creds.first { $0.kind == "api_key" && ($0.provider == prov || $0.name == a.loginEnv) }
        let usage = fleet.usage.filter { $0.login.hasPrefix("\(a.harness):subscription") || ($0.provider == prov && $0.login.hasSuffix(":subscription")) }
        let machines = fleet.machines.filter { $0.status == "approved" && (a.machines.isEmpty || a.machines.contains($0.name)) }
        Form {
            Section("Setup") {
                Picker("Model", selection: Binding(get: { a.model }, set: { v in save { $0.model = v } })) {
                    ForEach(Array(Set([a.model] + modelsFor(a.harness))).filter { !$0.isEmpty }.sorted(), id: \.self) {
                        Text(Fmt.model($0)).tag($0)
                    }
                }
                .accessibilityIdentifier("agent-model")
                LabeledContent("Login", value: loginWords(prov: prov, sub: sub, key: key))
                if a.login != "api_key", let key {
                    LabeledContent("Fallback", value: "\(key.name) · $\(Int(model.settings?.dailySpendCapUsd ?? 20)) a day")
                }
                LabeledContent("Runs On", value: machines.isEmpty ? "None" : machines.map(\.name).joined(separator: ", "))
                Picker("Threads at Once", selection: Binding(get: { Int(a.maxParallel) }, set: { v in save { $0.maxParallel = Int32(v) } })) {
                    ForEach(Array(Set([Int(a.maxParallel), 1, 2, 3, 4, 5])).sorted(), id: \.self) { Text("\($0)").tag($0) }
                }
            }
            if a.login != "api_key", !usage.isEmpty {
                Section("Usage") {
                    ForEach(usage, id: \.self) { u in
                        let weekly = u.window == "7d" || u.window == "week"
                        Meter(label: weekly ? "Weekly limit" : "5-hour limit",
                              value: "\(Int((u.utilization * 100).rounded()))%" + (u.resetsMs > 0 ? " · resets \(weekly ? Fmt.dayTime(u.resetsMs) : Fmt.clock(u.resetsMs))" : ""),
                              pct: u.utilization * 100)
                    }
                }
                .accessibilityIdentifier("usage")
            }
            Section("Without Asking, on Dev") {
                Toggle("Run Tests and Linters", isOn: Binding(get: { a.autoTests }, set: { v in save { $0.autoTests = v } }))
                Toggle("Edit Files and Open PRs", isOn: Binding(get: { a.autoEdits }, set: { v in save { $0.autoEdits = v } }))
                Toggle("Install Packages", isOn: Binding(get: { a.autoPackages }, set: { v in save { $0.autoPackages = v } }))
                    .accessibilityIdentifier("auto-packages")
            }
        }
        .formStyle(.grouped)
        .accessibilityIdentifier("agent-detail")
        .task(id: a.id) { creds = await loadCredentials(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func loginWords(prov: String, sub: Credential?, key: Credential?) -> String {
        if a.login == "api_key" { return a.loginEnv.isEmpty ? key?.name ?? "API key" : a.loginEnv }
        if prov == "anthropic", let sub {
            guard sub.expiresMs > 0 else { return "Claude subscription" }
            return "Claude subscription · expires \(Fmt.date(sub.expiresMs).formatted(date: .abbreviated, time: .omitted))"
        }
        return subscriptionName[prov] ?? "Subscription"
    }

    private func save(_ change: (inout Agent) -> Void) {
        var n = a
        change(&n)
        Task {
            if await model.run(.agentSet(.with { $0.agent = n })) != nil { await changed() }
        }
    }
}

/// Add an Agent: harness, then model and key, then machines and defaults.
struct AddAgentSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let saved: (Agent) -> Void
    @State private var step = 0
    @State private var harness = "opencode"
    @State private var agentModel = modelsFor("opencode").first ?? ""
    @State private var login = "api_key"
    @State private var loginEnv = ""
    @State private var machines: [String] = []
    @State private var autoTests = true
    @State private var autoEdits = true
    @State private var autoPackages = false
    @State private var max = 2
    @State private var newKey = false
    @State private var creds: [Credential] = []
    @State private var err = ""

    var body: some View {
        let keys = creds.filter { $0.kind == "api_key" }
        let approved = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        let hasSub = ["claude-code", "codex", "computer-use"].contains(harness)
        NavigationStack {
            Form {
                Section { StepDots(count: 3, current: step) }.listRowBackground(Color.clear)
                switch step {
                case 0:
                    Section("Harness") {
                        ForEach(harnessList, id: \.self) { h in
                            pick(Fmt.harness(h), harness == h) {
                                harness = h
                                agentModel = modelsFor(h).first ?? ""
                                login = ["claude-code", "codex", "computer-use"].contains(h) ? "subscription" : "api_key"
                            }
                            .accessibilityIdentifier("harness-\(h)")
                        }
                    }
                case 1:
                    Section("Model") {
                        ForEach(modelsFor(harness), id: \.self) { m in pick(Fmt.model(m), agentModel == m) { agentModel = m } }
                    }
                    Section("Key") {
                        if hasSub {
                            pick(subscriptionName[providerOf(harness)] ?? "Subscription", login == "subscription") { login = "subscription" }
                        }
                        ForEach(keys, id: \.key) { k in
                            pick(k.name, login == "api_key" && loginEnv == k.name, mono: true) {
                                login = "api_key"
                                loginEnv = k.name
                            }
                        }
                        Button("Add a New Key…") { newKey = true }.foregroundStyle(Theme.text)
                    }
                default:
                    Section("Can Run On") {
                        ForEach(approved, id: \.self) { m in
                            Toggle(m, isOn: Binding(get: { machines.contains(m) }, set: { on in
                                machines = on ? machines + [m] : machines.filter { $0 != m }
                            }))
                        }
                    }
                    Section("Without Asking, on Dev") {
                        Toggle("Run Tests and Linters", isOn: $autoTests)
                        Toggle("Edit Files, Open PRs", isOn: $autoEdits)
                        Toggle("Install Packages", isOn: $autoPackages)
                    }
                    Section {
                        Picker("Threads at Once", selection: $max) { ForEach(1...5, id: \.self) { Text("\($0)").tag($0) } }
                    }
                }
                if !err.isEmpty { Section { Text(err).foregroundStyle(Theme.danger) } }
            }
            .formStyle(.grouped)
            .accessibilityIdentifier("add-agent-sheet")
            .navigationTitle("Add an Agent")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(step > 0 ? "Back" : "Cancel") { if step > 0 { step -= 1 } else { dismiss() } }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(step == 2 ? "Add Agent" : "Continue") {
                        if step == 1, machines.isEmpty { machines = approved }
                        if step == 2 { Task { await save(all: approved) } } else { step += 1 }
                    }
                    .disabled(step == 1 && (agentModel.isEmpty || (login == "api_key" && loginEnv.isEmpty)))
                    .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.large])
        .frame(minWidth: 520, minHeight: 480)
        .sheet(isPresented: $newKey) {
            AddCredentialSheet(initialKind: "api_key") { k in
                newKey = false
                login = "api_key"
                loginEnv = k.split(separator: ":").dropFirst().first.map(String.init) ?? ""
                Task { creds = await loadCredentials(client) }
            }
        }
        .task { creds = await loadCredentials(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func pick(_ label: String, _ on: Bool, mono: Bool = false, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack {
                Text(label).font(mono ? .system(.body, design: .monospaced) : .body)
                Spacer()
                if on { Image(systemName: "checkmark") }
            }
        }
        .foregroundStyle(Theme.text)
    }

    private func save(all: [String]) async {
        let a = Agent.with {
            $0.harness = harness
            $0.model = agentModel
            $0.login = login
            $0.loginEnv = login == "api_key" ? loginEnv : ""
            $0.machines = Set(machines) == Set(all) ? [] : machines
            $0.maxParallel = Int32(max)
            $0.autoTests = autoTests
            $0.autoEdits = autoEdits
            $0.autoPackages = autoPackages
        }
        do {
            let r = try await client.call(.agentSet(.with { $0.agent = a }), { if case .agents(let x) = $0 { x } else { nil } })
            if let last = r.agents.last { saved(last) }
        } catch {
            err = error.localizedDescription
        }
    }
}
