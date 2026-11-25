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
    var embedded = false
    @State private var agents: [Agent] = []
    @State private var loaded = false
    @State private var add = false
    @State private var selection: String? = "coordinator"

    var body: some View {
        Loading(ready: loaded, failed: client.loadFailure("agents", loaded: loaded, model: model)) {
            if nav.compact {
                Form {
                    SubscriptionMeters()
                    if !agents.isEmpty {
                        Sec("Agents") {
                            ForEach(agents, id: \.id) { a in
                                Button { nav.open(.agent(a.id)) } label: {
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(Fmt.harness(a.harness)).font(Theme.F.body).foregroundStyle(Theme.text)
                                        Text(a.machines.isEmpty ? "Any machine with it" : a.machines.joined(separator: ", "))
                                            .font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                                    }
                                    .frame(maxWidth: .infinity, alignment: .leading)
                                    .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)
                                .accessibilityIdentifier("agent-row")
                            }
                        }
                        .region("agent-list")
                    }
                    if let hosts = model.settings?.coordinatorHosts, !hosts.isEmpty {
                        Sec {
                            Button { nav.open(.agent("coordinator")) } label: {
                                HStack {
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text("Coordinator").font(Theme.F.body).foregroundStyle(Theme.text)
                                        Text(hosts.map { Fmt.harness($0.harness) }.joined(separator: ", then "))
                                            .font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                                        if let s = model.settings, s.switchOnLimit || s.switchBackAfterReset {
                                            Text([s.switchOnLimit ? "Switches on limit" : "", s.switchBackAfterReset ? "back after reset" : ""]
                                                .filter { !$0.isEmpty }.joined(separator: ", "))
                                                .font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                                        }
                                    }
                                    Spacer()
                                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                                }
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("coordinator-row")
                        }
                    } else {
                        CoordinatorSections(agents: agents)
                    }
                }
                .boardForm()
                .refreshable { agents = await loadAgents(client) }
            } else {
                HStack(spacing: 0) {
                    List(selection: $selection) {
                        VStack(alignment: .leading, spacing: 2) {
                            Text("Coordinator").font(Theme.F.headline)
                            if let h = model.settings?.coordinatorHosts.first {
                                Text("\(Fmt.harness(h.harness)) · \(Fmt.model(h.model))").font(Theme.F.footnote).foregroundStyle(Theme.text2)
                            }
                        }
                        .tag("coordinator")
                        Sec("Agents") {
                            ForEach(agents, id: \.id) { a in
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(Fmt.harness(a.harness)).font(Theme.F.headline)
                                    Text(Fmt.model(a.model)).font(Theme.F.footnote).foregroundStyle(Theme.text2)
                                }
                                .tag(a.id)
                                .accessibilityIdentifier("agent-row")
                            }
                        }
                    }
                    .scrollContentBackground(.hidden)
                    .background(Theme.bg)
                    .region("agent-list")
                    .frame(width: 280)
                    Group {
                        if let a = agents.first(where: { $0.id == selection }) {
                            AgentDetail(a: a) { agents = await loadAgents(client) }
                        } else {
                            Form { CoordinatorSections(agents: agents) }.boardForm()
                        }
                    }
                    .frame(maxWidth: .infinity)
                }
            }
        } skeleton: {
            CellsSkeleton(groups: [2, 3])
        }
        .navigationTitle(embedded ? "Machines" : "Agents")
        .connectionUnderBar()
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
        .task {
            agents = await loadAgents(client)
            loaded = true
        }
    }
}

struct AgentDetailScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var agents: [Agent]?

    var body: some View {
        Group {
            if id == "coordinator" {
                Form { CoordinatorSections(agents: agents ?? [], meters: !nav.compact) }.boardForm().navigationTitle("Coordinator")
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

/// Each subscription's use of its window: a bar, the percent and when it resets.
struct SubscriptionMeters: View {
    @Environment(Client.self) private var client

    var body: some View {
        let usage = client.fleet().usage.filter { $0.login.hasSuffix(":subscription") || $0.login.contains("subscription") }
        if !usage.isEmpty {
            Sec("Subscriptions") {
                ForEach(Array(usage.enumerated()), id: \.offset) { _, u in
                    Meter(label: ["anthropic": "Claude", "openai": "ChatGPT", "xai": "SuperGrok", "google": "Gemini"][u.provider] ?? u.provider,
                          value: "\(Int((u.utilization * 100).rounded()))%" + (u.resetsMs > 0 ? " · resets \(Fmt.clock(u.resetsMs))" : ""),
                          pct: u.utilization * 100)
                }
            }
            .region("subscriptions")
        }
    }
}

/// The coordinator's hosts, in failover order, and when to switch between them.
struct CoordinatorSections: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let agents: [Agent]
    /// iPhone shows the meters at the top of Agents instead.
    var meters = true
    @State private var sheet: Int?
    @State private var adding = false

    var body: some View {
        if let s = model.settings {
            let hosts = s.coordinatorHosts
            Sec(Theme.mac ? "Coordinator" : "Coordinator order") {
                ForEach(Array(hosts.enumerated()), id: \.offset) { i, h in
                    Button { sheet = i } label: {
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(Fmt.harness(h.harness)).font(Theme.F.body).foregroundStyle(Theme.text)
                                Text(hostWords(h)).font(Theme.F.sub).foregroundStyle(Theme.text2)
                            }
                            Spacer()
                            if hosts.count > 1 {
                                Image(systemName: "line.3.horizontal").font(.scaled(size: 15)).foregroundStyle(Theme.text3)
                            }
                        }
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("host")
                }
                .onMove { from, to in
                    var next = hosts
                    next.move(fromOffsets: from, toOffset: to)
                    save(s) { $0.coordinatorHosts = next }
                }
                Button { adding = true } label: {
                    HStack {
                        Text("Add Host").font(Theme.F.body).foregroundStyle(Theme.text)
                        Spacer()
                        Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                    }
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("add-host")
            }
            .region("hosts")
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
            Sec {
                Toggle("Switch on Limit or Error", isOn: Binding(get: { s.switchOnLimit }, set: { v in save(s) { $0.switchOnLimit = v } }))
                Toggle("Switch Back After Reset", isOn: Binding(get: { s.switchBackAfterReset }, set: { v in save(s) { $0.switchBackAfterReset = v } }))
            }
            if meters { SubscriptionMeters() }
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
                    Sec { Button("Remove Host", role: .destructive) { remove() } }
                }
            }
            .boardForm()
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
        .sheetStyle()
        .sheetSize(440, 300)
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
            Sec("Setup") {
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
                Sec("Usage") {
                    ForEach(usage, id: \.self) { u in
                        let weekly = u.window == "7d" || u.window == "week"
                        Meter(label: weekly ? "Weekly limit" : "5-hour limit",
                              value: "\(Int((u.utilization * 100).rounded()))%" + (u.resetsMs > 0 ? " · resets \(weekly ? Fmt.dayTime(u.resetsMs) : Fmt.clock(u.resetsMs))" : ""),
                              pct: u.utilization * 100)
                    }
                }
                .accessibilityIdentifier("usage")
            }
            Sec("Without Asking, on Dev") {
                Toggle("Run Tests and Linters", isOn: Binding(get: { a.autoTests }, set: { v in save { $0.autoTests = v } }))
                Toggle("Edit Files and Open PRs", isOn: Binding(get: { a.autoEdits }, set: { v in save { $0.autoEdits = v } }))
                Toggle("Install Packages", isOn: Binding(get: { a.autoPackages }, set: { v in save { $0.autoPackages = v } }))
                    .accessibilityIdentifier("auto-packages")
            }
        }
        .boardForm()
        .region("agent-detail")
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
                Sec { StepDots(count: 3, current: step) }.listRowBackground(Color.clear)
                switch step {
                case 0:
                    Sec("Harness") {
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
                    Sec("Model") {
                        ForEach(modelsFor(harness), id: \.self) { m in pick(Fmt.model(m), agentModel == m) { agentModel = m } }
                    }
                    Sec("Key") {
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
                    Sec("Can Run On") {
                        ForEach(approved, id: \.self) { m in
                            Toggle(m, isOn: Binding(get: { machines.contains(m) }, set: { on in
                                machines = on ? machines + [m] : machines.filter { $0 != m }
                            }))
                        }
                    }
                    Sec("Without Asking, on Dev") {
                        Toggle("Run Tests and Linters", isOn: $autoTests)
                        Toggle("Edit Files, Open PRs", isOn: $autoEdits)
                        Toggle("Install Packages", isOn: $autoPackages)
                    }
                    Sec {
                        Picker("Threads at Once", selection: $max) { ForEach(1...5, id: \.self) { Text("\($0)").tag($0) } }
                    }
                }
                if !err.isEmpty { Sec { Text(err).foregroundStyle(Theme.danger) } }
            }
            .boardForm()
            .region("add-agent-sheet")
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
        .sheetStyle()
        .sheetSize(520, 480)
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
