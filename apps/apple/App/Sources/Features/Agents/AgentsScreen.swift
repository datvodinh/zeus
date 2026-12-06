import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

typealias Agent = Protocol_V1_Agent

typealias CoordinatorHost = Protocol_V1_CoordinatorHost

func providerOf(_ h: String, _ model: String = "") -> String {
    ["claude-code": "anthropic", "codex": "openai", "gemini-cli": "google", "grok-build": "xai", "computer-use": "anthropic"][h]
        ?? (model.contains("/") ? String(model.split(separator: "/").first ?? "") : "openrouter")
}

let harnessList = ["claude-code", "codex", "opencode", "computer-use", "gemini-cli", "grok-build"]

/// A host is an agent and a model; it runs on what its worker is signed in with.
@MainActor private func hostWords(_ h: CoordinatorHost) -> String {
    h.noLogin ? "No worker is signed in to \(Fmt.harness(h.harness))" : Fmt.model(h.model)
}

/// The coordinator's hosts and every agent. iPhone: one page; wide: a list beside the detail.
struct AgentsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var agents: [Agent] = []
    @State private var loaded = false
    @State private var add = false
    @State private var selection: String? = "coordinator"

    var body: some View {
        Loading(ready: loaded, failed: client.loadFailure("agents", loaded: loaded, model: model)) {
            if nav.compact {
                ScrollView {
                    VStack(alignment: .leading, spacing: Theme.S.section) {
                        HarnessRows()
                        Group2(head: "Coordinator") {
                            let hosts = model.settings?.coordinatorHosts ?? []
                            Button {
                                nav.open(.agent("coordinator"))
                            } label: {
                                HStack(spacing: 14) {
                                    VStack(alignment: .leading, spacing: 1) {
                                        Text(hosts.isEmpty ? "Not set up" : hosts.map { Fmt.harness($0.harness) }.joined(separator: ", then "))
                                            .font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                                        if let s = model.settings, !hosts.isEmpty, s.switchOnLimit || s.switchBackAfterReset {
                                            Text(
                                                [s.switchOnLimit ? "Switches on limit" : "", s.switchBackAfterReset ? "back after reset" : ""]
                                                    .filter { !$0.isEmpty }.joined(separator: ", ")
                                            )
                                            .font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                                        }
                                    }
                                    .padding(.vertical, 10)
                                    Spacer(minLength: 8)
                                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                                }
                                .padding(.horizontal, Theme.S.cell)
                                .frame(maxWidth: .infinity, minHeight: Theme.S.cellHeight, alignment: .leading)
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("coordinator-row")
                        }
                    }
                    .padding(.top, 4)
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.bottom, 120)
                }
                .screen()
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
        .navigationTitle("Agents")
        .inlineTitle()
        .connectionCapsule()
        .toolbar {
            if !nav.compact {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        add = true
                    } label: {
                        Label("Add Agent", systemImage: "plus")
                    }
                    .accessibilityIdentifier("add-agent")
                }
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
                    Meter(
                        label: ["anthropic": "Claude", "openai": "ChatGPT", "xai": "SuperGrok", "google": "Gemini"][u.provider] ?? u.provider,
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
                    Button {
                        sheet = i
                    } label: {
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
                Button {
                    adding = true
                } label: {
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
            .sheet(
                isPresented: Binding(
                    get: { sheet != nil || adding },
                    set: {
                        if !$0 {
                            sheet = nil
                            adding = false
                        }
                    })
            ) {
                HostSheet(
                    host: sheet.map { hosts[$0] }, canRemove: hosts.count > 1,
                    save: { h in
                        var next = hosts
                        if let i = sheet { next[i] = h } else { next.append(h) }
                        sheet = nil
                        adding = false
                        save(s) { $0.coordinatorHosts = next }
                    },
                    remove: {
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

    var body: some View {
        let h = harness.isEmpty ? host?.harness ?? "claude-code" : harness
        let m = model.isEmpty ? (host?.harness == h ? host?.model : nil) ?? "" : model == "-" ? "" : model
        NavigationStack {
            Form {
                Picker(
                    "Agent",
                    selection: Binding(
                        get: { h },
                        set: {
                            harness = $0
                            model = "-"
                        })
                ) {
                    ForEach(["claude-code", "codex", "opencode"], id: \.self) { Text(Fmt.harness($0)).tag($0) }
                }
                ModelCell(harness: h, selected: m) { model = $0.isEmpty ? "-" : $0 }
                Sec("Signed in") { SignedInOn(harness: h) }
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
                        save(
                            .with {
                                $0.harness = h
                                $0.model = m
                            })
                    }
                }
            }
        }
        .presentationDetents([.medium])
        .sheetStyle()
        .sheetSize(440, 340)
    }
}

/// One agent: model, where it is signed in, machines, threads at once, usage, and what it does on Dev without asking.
struct AgentDetail: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let a: Agent
    let changed: () async -> Void

    var body: some View {
        let fleet = client.fleet()
        let prov = providerOf(a.harness, a.model)
        let usage = fleet.usage.filter { $0.login.hasPrefix("\(a.harness):subscription") || ($0.provider == prov && $0.login.hasSuffix(":subscription")) }
        let machines = fleet.machines.filter { $0.status == "approved" && (a.machines.isEmpty || a.machines.contains($0.name)) }
        Form {
            Sec("Setup") {
                ModelCell(harness: a.harness, selected: a.model, id: "agent-model") { v in save { $0.model = v } }
                SignedInOn(harness: a.harness, only: a.machines)
                LabeledContent("Runs On", value: machines.isEmpty ? "None" : machines.map(\.name).joined(separator: ", "))
                Picker("Threads at Once", selection: Binding(get: { Int(a.maxParallel) }, set: { v in save { $0.maxParallel = Int32(v) } })) {
                    ForEach(Array(Set([Int(a.maxParallel), 1, 2, 3, 4, 5])).sorted(), id: \.self) { Text("\($0)").tag($0) }
                }
            }
            if !usage.isEmpty {
                Sec("Usage") {
                    ForEach(usage, id: \.self) { u in
                        let weekly = u.window == "7d" || u.window == "week"
                        Meter(
                            label: weekly ? "Weekly limit" : "5-hour limit",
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
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func save(_ change: (inout Agent) -> Void) {
        var n = a
        change(&n)
        Task {
            if await model.run(.agentSet(.with { $0.agent = n })) != nil { await changed() }
        }
    }
}
