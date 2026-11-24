import ClientKit
import CoreFFI
import SwiftUI

extension MachineVm {
    var activityWord: String {
        if !online { return "off" }
        return activity == "work" ? "work" : "idle"
    }

    var stateWord: String {
        if status == "pending" { return "Waiting for approval" }
        if role == "capability" { return online ? "Idle" : "Asleep" }
        switch activityWord {
        case "work": return "Working"
        case "idle": return "Ready"
        default: return "Asleep"
        }
    }
}

/// Working threads by the machine their latest run is on.
@MainActor
func workByMachine(_ model: AppModel, _ client: Client) -> [String: [ThreadVm]] {
    var out: [String: [ThreadVm]] = [:]
    for t in model.allThreads() where t.state == "working" {
        if let m = client.thread(t.id).runs.last?.machine, !m.isEmpty { out[m, default: []].append(t) }
    }
    return out
}

struct MachinesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var query = ""
    @State private var add = false

    var body: some View {
        let fleet = client.fleet()
        let work = workByMachine(model, client)
        let list = fleet.machines.filter { $0.status != "revoked" && (query.isEmpty || $0.name.localizedCaseInsensitiveContains(query)) }
        ScrollView {
            LazyVGrid(columns: [GridItem(.adaptive(minimum: 220), spacing: 12)], spacing: 12) {
                ForEach(list) { m in
                    Button { nav.open(.machine(m.id)) } label: { MachineCard(machine: m, working: work[m.id] ?? []) }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("machine-card")
                }
            }
            .padding(16)
            .accessibilityIdentifier("machines-grid")
        }
        .navigationTitle("Machines")
        .searchable(text: $query)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button { add = true } label: { Label("Add Machine", systemImage: "plus") }
                    .accessibilityIdentifier("add-machine")
            }
        }
        .sheet(isPresented: $add) { AddMachineSheet() }
        .task(id: "fleet") { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
    }
}

struct MachineCard: View {
    let machine: MachineVm
    let working: [ThreadVm]

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            ZStack {
                RoundedRectangle(cornerRadius: 10).fill(Theme.surface2)
                if machine.role == "capability" {
                    VStack(spacing: 6) {
                        Text("\(machine.commands.count) \(machine.commands.count == 1 ? "command" : "commands")")
                            .foregroundStyle(Theme.text2)
                            .accessibilityIdentifier("node-face")
                        Text("Node").font(.caption.weight(.semibold)).padding(.horizontal, 8).padding(.vertical, 2)
                            .background(Capsule().fill(Theme.surface3))
                    }
                } else if let t = working.first {
                    ThreadFace(thread: t)
                } else {
                    Text(machine.online ? "Idle" : "Asleep").foregroundStyle(Theme.text3)
                }
            }
            .aspectRatio(16 / 10, contentMode: .fit)
            .clipShape(RoundedRectangle(cornerRadius: 10))
            HStack(spacing: 6) {
                Circle().fill(machine.activityWord == "off" ? Theme.text3 : machine.activityWord == "work" ? Color.white : Theme.text2)
                    .frame(width: 7, height: 7)
                Text(machine.name).font(.subheadline.weight(.semibold))
            }
            Text("\(Fmt.env(machine.env)) · \(machine.stateWord)").font(.caption).foregroundStyle(Theme.text2)
        }
        .padding(8)
        .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
    }
}

struct MachineDetailScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var leases: [(String, Protocol_V1_LeaseInfo)] = []
    @State private var calls: [Protocol_V1_CapabilityCallInfo] = []
    @State private var confirm = false

    var body: some View {
        let fleet = client.fleet()
        Group {
            if let m = fleet.machines.first(where: { $0.id == id }) {
                ScrollView {
                    Group {
                        if m.status == "pending" {
                            ApproveMachine(machine: m)
                        } else if m.role == "capability" {
                            node(m)
                        } else {
                            computer(m, working: workByMachine(model, client)[m.id] ?? [])
                        }
                    }
                    .padding(16)
                    .frame(maxWidth: 760)
                    .frame(maxWidth: .infinity)
                }
                .navigationTitle(m.name)
                .navigationSubtitle(m.role == "capability" ? "Node · \(Fmt.env(m.env))" : "\(Fmt.env(m.env)) · \(m.stateWord.lowercased())")
            } else {
                EmptyState(title: "")
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task(id: id) { await load() }
    }

    private func load() async {
        if let c = try? await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }) {
            let name = client.fleet().machines.first { $0.id == id }?.name ?? ""
            leases = c.credentials.flatMap { cr in
                cr.leases.filter { $0.machineName == name && $0.expiresMs > Fmt.nowMs() }.map { (cr.name, $0) }
            }
        }
        while !Task.isCancelled {
            if let r = try? await client.call(.nodeCalls(.with { $0.machine = id }), { if case .nodeCalls(let x) = $0 { x } else { nil } }) {
                calls = r.calls
            }
            try? await Task.sleep(for: .seconds(15))
        }
    }

    private func decide(_ m: MachineVm, env: String, harnesses: [String], hostScripts: Bool? = nil) {
        Task {
            await model.run(.machineDecide(.with {
                $0.machine = m.id
                $0.decision = "update"
                $0.env = env
                $0.harnesses = harnesses
                if let hostScripts { $0.hostScripts = hostScripts }
            }))
        }
    }

    private func envPicker(_ m: MachineVm) -> some View {
        Picker("Environment", selection: Binding(get: { m.env }, set: { decide(m, env: $0, harnesses: m.harnesses) })) {
            Text("Dev").tag("dev")
            Text("Staging").tag("staging")
            Text("Prod").tag("prod")
        }
        .labelsHidden()
        .accessibilityIdentifier("machine-env")
    }

    @ViewBuilder
    private func computer(_ m: MachineVm, working: [ThreadVm]) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            if let t = working.first {
                ThreadFace(thread: t)
                    .aspectRatio(16 / 10, contentMode: .fit)
                    .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface2))
                    .clipShape(RoundedRectangle(cornerRadius: Theme.radius))
            }
            if !working.isEmpty {
                Group2(head: "Working on") {
                    ForEach(Array(working.enumerated()), id: \.element.id) { i, w in
                        if i > 0 { Sep() }
                        Cell(w.title, value: model.project(w.project)?.name ?? "") { nav.open(.thread(w.id)) }
                    }
                }
            }
            Group2(head: "Access") {
                Cell(label: "Environment") { envPicker(m) }
                Sep()
                Cell("Agents", value: m.harnesses.filter { $0 != "script" }.map(Fmt.harness).joined(separator: ", "))
            }
            if !leases.isEmpty {
                Group2(head: "Leased now") {
                    ForEach(Array(leases.enumerated()), id: \.offset) { i, l in
                        if i > 0 { Sep() }
                        Cell(l.0, value: Fmt.minutesLeft(l.1.expiresMs), mono: true)
                    }
                }
            }
            Group2(head: "Scripts") {
                Cell("Sandbox", value: m.sandbox ? "Available" : "Not on this computer").accessibilityIdentifier("machine-sandbox")
                Sep()
                Cell(label: "Run Outside the Sandbox") {
                    Toggle("Run Outside the Sandbox", isOn: Binding(get: { m.hostScripts }, set: {
                        decide(m, env: m.env, harnesses: [], hostScripts: $0)
                    }))
                    .labelsHidden()
                }
            }
            remove(m)
        }
        .accessibilityIdentifier("machine-detail")
    }

    @ViewBuilder
    private func node(_ m: MachineVm) -> some View {
        let allowed = model.projects.filter { $0.machines.isEmpty || $0.machines.contains(m.name) }
        VStack(alignment: .leading, spacing: 14) {
            Group2(head: "Commands") {
                ForEach(Array(m.commands.enumerated()), id: \.offset) { i, c in
                    if i > 0 { Sep() }
                    Cell(c.signature, value: c.write ? "Write" : "Read", mono: true).accessibilityIdentifier("node-command")
                }
            }
            if !calls.isEmpty {
                Group2(head: "Recent calls") {
                    ForEach(Array(calls.enumerated()), id: \.offset) { i, r in
                        if i > 0 { Sep() }
                        let today = Calendar.current.isDateInToday(Fmt.date(r.atMs))
                        Cell("\(today ? Fmt.clock(r.atMs) : Fmt.dayTime(r.atMs)) · \(r.threadTitle)", value: callResult(r),
                             action: r.thread.isEmpty ? nil : { nav.open(.thread(r.thread)) })
                            .accessibilityIdentifier("node-call")
                    }
                }
            }
            Group2(head: "Access") {
                Cell(label: "Environment") { envPicker(m) }
                Sep()
                Cell("Projects", value: allowed.count == model.projects.count ? "All projects"
                     : allowed.isEmpty ? "None" : allowed.map(\.name).joined(separator: ", "))
            }
            remove(m)
        }
        .accessibilityIdentifier("node-detail")
    }

    private func callResult(_ r: Protocol_V1_CapabilityCallInfo) -> String {
        switch r.status {
        case "ok": return "Succeeded · \(r.rows) \(r.rows == 1 ? "row" : "rows")"
        case "denied": return "Denied"
        case "running": return "Running"
        default: return "Failed"
        }
    }

    private func remove(_ m: MachineVm) -> some View {
        Button("Remove…", role: .destructive) { confirm = true }
            .buttonStyle(PillButtonStyle(destructive: true))
            .accessibilityIdentifier("remove")
            .confirmationDialog("Remove \(m.name)?", isPresented: $confirm) {
                Button("Remove \(m.name)", role: .destructive) {
                    Task {
                        if await model.run(.machineDecide(.with { $0.machine = m.id; $0.decision = "revoke" })) != nil { nav.back() }
                    }
                }
                .accessibilityIdentifier("remove-confirm")
            }
    }
}

/// Approve a machine waiting to join: its environment and the agents to install.
struct ApproveMachine: View {
    @Environment(AppModel.self) private var model
    let machine: MachineVm
    var onApproved: (() -> Void)?
    @State private var env = "dev"
    @State private var on: Set<String> = []
    @State private var error = ""

    private var offered: [String] {
        (machine.harnesses.isEmpty ? ["claude-code", "codex", "computer-use"] : machine.harnesses).filter { $0 != "script" }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            VStack(alignment: .leading) {
                Text(machine.name).font(.headline)
                Text([machine.os, machine.arch].filter { !$0.isEmpty }.joined(separator: " · ")).font(.caption).foregroundStyle(Theme.text2)
            }
            Group2(head: "Environment") {
                ForEach(Array([("dev", "Dev"), ("staging", "Staging"), ("prod", "Prod")].enumerated()), id: \.offset) { i, e in
                    if i > 0 { Sep() }
                    Cell(label: e.1, action: { env = e.0 }) {
                        if env == e.0 { Image(systemName: "checkmark").foregroundStyle(Theme.text) }
                    }
                    .accessibilityIdentifier("env-\(e.0)")
                }
            }
            Group2(head: "Agents to install") {
                ForEach(Array(offered.enumerated()), id: \.offset) { i, h in
                    if i > 0 { Sep() }
                    Cell(label: Fmt.harness(h)) {
                        Toggle(Fmt.harness(h), isOn: Binding(get: { on.contains(h) }, set: { if $0 { on.insert(h) } else { on.remove(h) } }))
                            .labelsHidden()
                    }
                }
            }
            if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).font(.footnote) }
            HStack {
                Button("Reject") { decide("revoke") }.buttonStyle(.pillDestructiveLarge).accessibilityIdentifier("reject")
                Spacer()
                Button("Approve and Add") { decide("approve") }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("approve-add")
            }
        }
        .accessibilityIdentifier("approve-machine")
        .onAppear {
            env = machine.env.isEmpty ? "dev" : machine.env
            on = Set(offered.filter { $0 != "codex" })
        }
    }

    private func decide(_ decision: String) {
        Task {
            guard let client = model.client else { return }
            do {
                try await client.send(.machineDecide(.with {
                    $0.machine = machine.id
                    $0.decision = decision
                    $0.env = decision == "approve" ? env : ""
                    $0.harnesses = decision == "approve" ? offered.filter { on.contains($0) } : []
                }))
                if decision == "approve" {
                    model.show("\(machine.name) is ready")
                    onApproved?()
                }
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

/// The one command (with its code) that pairs a computer, for Mac, Linux or Windows.
struct PairCommand: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @State private var os = 0
    @State private var code: Protocol_V1_SetupCode?
    @State private var error = ""

    var body: some View {
        let cmd = code.map { os == 2 ? $0.windowsCommand : $0.command } ?? ""
        VStack(alignment: .leading, spacing: 14) {
            Picker("Operating system", selection: $os) {
                Text("Mac").tag(0)
                Text("Linux").tag(1)
                Text("Windows").tag(2)
            }
            .pickerStyle(.segmented)
            .frame(maxWidth: 300)
            HStack(alignment: .top) {
                Text(cmd)
                    .font(.system(.footnote, design: .monospaced))
                    .textSelection(.enabled)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .accessibilityIdentifier("command")
                Button("Copy") {
                    Clipboard.copy(cmd)
                    model.show("Copied")
                }
                .buttonStyle(.pill)
            }
            .padding(12)
            .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
            HStack(spacing: 10) {
                ProgressView().controlSize(.small)
                Text("Waiting…").font(.footnote)
            }
            if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).font(.footnote) }
        }
        .accessibilityIdentifier("pair-command")
        .task {
            while !Task.isCancelled {
                if code == nil || (code?.expiresMs ?? 0) < Fmt.nowMs() {
                    do {
                        code = try await client.call(.setupCodeCreate(.with { $0.role = "computer"; $0.env = "dev" }),
                                                     { if case .setupCode(let x) = $0 { x } else { nil } })
                    } catch {
                        self.error = error.localizedDescription
                    }
                }
                try? await Task.sleep(for: .seconds(15))
            }
        }
    }
}

/// Add a Machine: the command, then approve the computer that shows up.
struct AddMachineSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @State private var known: Set<String>?

    var body: some View {
        let fleet = client.fleet()
        let fresh = fleet.machines.first { m in m.status == "pending" || !(known?.contains(m.id) ?? true) }
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    StepDots(count: 4, current: fresh?.status == "pending" ? 2 : 0)
                    if let fresh, fresh.status == "pending" {
                        ApproveMachine(machine: fresh) { dismiss() }
                    } else {
                        PairCommand()
                    }
                }
                .padding(20)
            }
            .navigationTitle("Add a Machine")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
            }
        }
        .presentationDetents([.large])
        .frame(minWidth: 520, minHeight: 460)
        .onAppear { known = Set(fleet.machines.map(\.id)) }
        .onChange(of: fresh?.status) { _, s in if s == "approved" { dismiss() } }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

struct StepDots: View {
    let count: Int
    let current: Int

    var body: some View {
        HStack(spacing: 6) {
            ForEach(0..<count, id: \.self) { i in
                Circle().fill(i == current ? Theme.text : Theme.text3).frame(width: 6, height: 6)
            }
        }
        .frame(maxWidth: .infinity)
    }
}

enum Clipboard {
    static func copy(_ s: String) {
        #if os(iOS)
        UIPasteboard.general.string = s
        #else
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(s, forType: .string)
        #endif
    }
}
