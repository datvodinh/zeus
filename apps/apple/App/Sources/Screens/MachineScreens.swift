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

/// The Machines tab and screen. iPhone: one grouped list, Agents and Credentials as pushed pages, then the machine
/// tiles. Wide: the tiles, or a list beside the selected machine.
struct MachinesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var query = ""
    @State private var add = false
    @State private var selected: String?
    @State private var agents: [Agent] = []
    @State private var creds: [Credential] = []

    var body: some View {
        let fleet = client.fleet()
        let work = workByMachine(model, client)
        let all = fleet.machines.filter { $0.status != "revoked" }
        let list = all.filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
        Group {
            if !nav.compact, let sel = selected, list.contains(where: { $0.id == sel }) {
                HStack(spacing: 0) {
                    ScrollView {
                        LazyVStack(spacing: 2) {
                            ForEach(list) { m in row(m, work: work[m.id] ?? [], on: m.id == sel) }
                        }
                        .padding(10)
                    }
                    .frame(width: Theme.mac ? 240 : 300)
                    Rectangle().fill(Theme.macLine).frame(width: 0.5)
                    MachineDetailScreen(id: sel)
                        .frame(maxWidth: .infinity)
                }
                .background(Theme.bg.ignoresSafeArea())
            } else {
                Loading(ready: fleet.loaded, failed: client.loadFailure("Machines", loaded: fleet.loaded, model: model)) {
                    if nav.compact {
                        phone(list, work: work)
                    } else if all.isEmpty {
                        StateView(scene: .machines, title: "Pair your first machine", button: "Add Machine", buttonID: "add-machine") { add = true }
                    } else if list.isEmpty {
                        StateView(scene: .search, title: "No results for \u{201C}\(query)\u{201D}")
                    } else {
                        grid(list, work: work)
                    }
                } skeleton: {
                    GridSkeleton(dot: true)
                }
                .screen()
            }
        }
        .navigationTitle("Machines")
        .inlineTitle()
        .connectionUnderBar()
        .searchable(!nav.compact, text: $query)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button { add = true } label: { Label("Add Machine", systemImage: "plus") }
                    .accessibilityIdentifier("add-machine")
            }
        }
        .sheet(isPresented: $add) { AddMachineSheet() }
        .task(id: "fleet") { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
        .task(id: nav.compact) { if nav.compact { await loadPages() } }
    }

    private func loadPages() async {
        if model.debugState == "cold" || model.debugState == "error" { return }
        agents = await loadAgents(client)
        creds = await loadCredentials(client)
    }

    /// iPhone: Agents and Credentials as rows that push their pages, then a Machines label over the tiles.
    private func phone(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        let harnesses = agents.map { Fmt.harness($0.harness) }.reduce(into: [String]()) { if !$0.contains($1) { $0.append($1) } }
        let asks = creds.filter { $0.askEachTime || $0.env == "prod" }.count
        let keys = creds.isEmpty ? "" : "\(creds.count) \(creds.count == 1 ? "key" : "keys")" + (asks > 0 ? " \u{00B7} \(asks) ask every use" : "")
        return ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                Group2 {
                    Cell("Agents", sub: harnesses.joined(separator: " \u{00B7} "), action: { nav.open(.agents) })
                        .accessibilityIdentifier("open-agents")
                    Sep()
                    Cell("Credentials", sub: keys, action: { nav.open(.credentials) })
                        .accessibilityIdentifier("open-credentials")
                }
                .padding(.top, 4)
                if list.isEmpty {
                    StateView(scene: query.isEmpty ? .machines : .search,
                              title: query.isEmpty ? "Pair your first machine" : "No results for \u{201C}\(query)\u{201D}",
                              button: query.isEmpty ? "Add Machine" : nil, buttonID: "add-machine") { add = true }
                        .frame(height: 420)
                } else {
                    Header(text: "Machines")
                        .padding(.top, Theme.S.section)
                    tiles(list, work: work)
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, 120)
        }
        .refreshable {
            await client.refresh([Streams.fleet])
            await loadPages()
        }
    }

    private func tiles(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        LazyVGrid(columns: [GridItem(.adaptive(minimum: nav.compact ? 150 : 220), spacing: Theme.mac ? 18 : 12)],
                  alignment: .leading, spacing: Theme.mac ? 18 : 20) {
            ForEach(list) { m in
                Button {
                    if nav.compact { nav.open(.machine(m.id)) } else { selected = m.id }
                } label: { MachineCard(machine: m, working: work[m.id] ?? []) }
                    .buttonStyle(.card)
                    .accessibilityIdentifier("machine-card")
            }
        }
        .region("machines-grid")
    }

    private func grid(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        ScrollView {
            tiles(list, work: work)
                .padding(.horizontal, Theme.mac ? 24 : Theme.S.edge)
                .padding(.vertical, 8)
        }
        .refreshable { await client.refresh([Streams.fleet]) }
    }

    /// A machine in the list beside the detail: name, then environment and what it works on.
    private func row(_ m: MachineVm, work: [ThreadVm], on: Bool) -> some View {
        Button { selected = m.id } label: {
            VStack(alignment: .leading, spacing: 2) {
                Text(m.name).font(.scaled(size: Theme.mac ? 13 : 15, weight: .semibold)).foregroundStyle(Theme.text)
                Text("\(Fmt.env(m.env)) · \(work.first?.title ?? m.stateWord)")
                    .font(.scaled(size: Theme.mac ? 12 : 13)).foregroundStyle(Theme.text2).lineLimit(1)
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 8)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(on ? Theme.macRowOn : Color.clear))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("machine-row")
    }
}

/// A machine tile: its screen inside a fixed 16:10 tile, letterboxed on the raised matte so a phone shows as a
/// phone, then the name (17 semibold) and the status (glyph plus words).
struct MachineCard: View {
    let machine: MachineVm
    let working: [ThreadVm]

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous)
        VStack(alignment: .leading, spacing: 0) {
            ZStack {
                shape.fill(Theme.bg3)
                if machine.role == "capability" {
                    VStack(spacing: 6) {
                        Text("\(machine.commands.count) \(machine.commands.count == 1 ? "command" : "commands")")
                            .font(Theme.F.status)
                            .foregroundStyle(Theme.text2)
                            .accessibilityIdentifier("node-face")
                        Text("Node").font(.scaled(size: 12, weight: .semibold)).foregroundStyle(Theme.text2)
                            .padding(.horizontal, 8).frame(height: 22)
                            .background(Capsule().fill(Theme.fill3))
                    }
                } else if let t = working.first {
                    ThreadFace(thread: t, radius: Theme.R.inner)
                        .padding(6)
                } else {
                    CoverArt(seed: machine.id)
                }
            }
            .aspectRatio(16 / 10, contentMode: .fit)
            .clipShape(shape)
            .opacity(machine.online ? 1 : 0.45)
            Text(machine.name).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1).padding(.top, 9)
            StatusWords(mark, line).padding(.top, 2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
    }

    private var mark: Mark {
        if !machine.online { return .offline }
        return working.isEmpty ? .none : .running
    }

    private var line: String {
        if !machine.online {
            let d = machine.lastSeenMs > 0 ? Fmt.age(machine.lastSeenMs) : ""
            return d.isEmpty || d == "now" ? "Offline" : "Offline \u{00B7} \(d)"
        }
        if let t = working.first { return working.count > 1 ? "\(working.count) running" : t.title }
        let quiet = machine.lastActiveMs > 0 ? Fmt.age(machine.lastActiveMs) : ""
        return quiet.isEmpty || quiet == "now" ? "Idle" : "Idle \u{00B7} \(quiet)"
    }
}

struct MachineDetailScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    var details = false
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
                        } else if details || !nav.compact {
                            computer(m, working: workByMachine(model, client)[m.id] ?? [])
                        } else {
                            overview(m, working: workByMachine(model, client)[m.id] ?? [], desktops: DesktopWords.sorted(fleet.desktops.filter { $0.machine == m.id }))
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.vertical, 8)
                    .frame(maxWidth: 720)
                    .frame(maxWidth: .infinity)
                }
                .screen()
                .navigationTitle(Theme.mac ? m.name : details ? "Details" : m.name)
                .inlineTitle()
                .navigationSubtitle(Theme.mac ? (m.role == "capability" ? "Node · \(Fmt.env(m.env))" : "\(Fmt.env(m.env)) · \(m.stateWord.lowercased())") : "")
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
        PickCell(label: "Environment", selection: Binding(get: { m.env }, set: { decide(m, env: $0, harnesses: m.harnesses) }),
                 options: [("dev", "Dev"), ("staging", "Staging"), ("prod", "Prod")], id: "machine-env")
    }

    /// iPhone: the busiest desktop live on top, then Screen, Threads here, Agents and Details.
    @ViewBuilder
    private func overview(_ m: MachineVm, working: [ThreadVm], desktops: [DesktopVm]) -> some View {
        let top = desktops.first { $0.state == "ready" && $0.driver != "none" }
        let agents = m.harnesses.filter { $0 != "script" }.map(Fmt.harness)
        VStack(alignment: .leading, spacing: Theme.S.section) {
            StatusWords(m.online ? .running : .offline, [m.online ? "Online" : "Offline", osName(m.os), Fmt.env(m.env)].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                .frame(maxWidth: .infinity)
            if let top {
                Button { nav.open(.desktop(top.id)) } label: {
                    VStack(alignment: .leading, spacing: 10) {
                        DesktopPicture(desktop: top, radius: Theme.R.card)
                        StatusWords(.running, "\(top.title) \u{00B7} \(DesktopWords.driver(top))")
                            .padding(.horizontal, 4)
                    }
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("machine-live")
            }
            Group2 {
                if m.desktops || m.host {
                    let driving = desktops.filter { $0.state == "ready" && $0.driver == "agent" }
                    Cell("Screen", sub: screenLine(desktops.count, driving), action: { nav.open(.desktops(m.id)) })
                        .accessibilityIdentifier("machine-screen")
                    Sep()
                }
                Cell("Threads here", sub: working.isEmpty ? "None now" : working.map(\.title).joined(separator: " \u{00B7} "),
                     action: { nav.open(.machineThreads(m.id)) })
                    .accessibilityIdentifier("machine-threads")
                Sep()
                Cell("Agents", sub: agents.isEmpty ? "None" : agents.joined(separator: " \u{00B7} "), action: { nav.open(.agents) })
            }
            Group2 {
                Cell("Details", sub: [osName(m.os), m.arch, m.version].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "),
                     action: { nav.open(.machineDetails(m.id)) })
                    .accessibilityIdentifier("machine-details")
            }
        }
        .region("machine-detail")
    }

    private func osName(_ os: String) -> String {
        ["darwin": "macOS", "macos": "macOS", "linux": "Linux", "windows": "Windows"][os] ?? os
    }

    private func screenLine(_ n: Int, _ driving: [DesktopVm]) -> String {
        let count = n == 1 ? "1 desktop" : "\(n) desktops"
        guard let d = driving.first else { return count }
        return "\(count) \u{00B7} \(DesktopWords.agent(d)) driving \(driving.count == 1 ? "one" : "\(driving.count)")"
    }

    @ViewBuilder
    private func computer(_ m: MachineVm, working: [ThreadVm]) -> some View {
        let screens = m.desktops || m.host
        let desktops = client.fleet().desktops.filter { $0.machine == m.id }
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Button { if screens { nav.open(.desktops(m.id)) } } label: {
                Group {
                    if let t = working.first {
                        ThreadFace(thread: t, radius: 12)
                    } else {
                        Text(m.stateWord).font(Theme.F.caption).foregroundStyle(Theme.text3)
                            .frame(maxWidth: .infinity, maxHeight: .infinity)
                    }
                }
                .aspectRatio(16 / 10, contentMode: .fit)
                .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.bg3))
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                .padding(8)
                .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
            }
            .buttonStyle(.plain)
            .disabled(!screens)
            Text(m.name).font(Theme.F.title2).frame(maxWidth: .infinity)
            if screens {
                Group2 {
                    Cell("Screen", sub: screenLine(desktops.count, desktops.filter { $0.state == "ready" && $0.driver == "agent" }),
                         action: { nav.open(.desktops(m.id)) })
                        .accessibilityIdentifier("details-screen")
                }
            }
            if !working.isEmpty {
                Group2(head: "Working on") {
                    ForEach(Array(working.enumerated()), id: \.element.id) { i, w in
                        if i > 0 { Sep() }
                        Cell(w.title, sub: model.project(w.project)?.name ?? "", action: { nav.open(.thread(w.id)) })
                    }
                }
            }
            Group2 {
                envPicker(m)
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
                ToggleCell(label: "Run Outside the Sandbox", isOn: Binding(get: { m.hostScripts }, set: {
                    decide(m, env: m.env, harnesses: [], hostScripts: $0)
                }))
            }
            remove(m)
        }
        .region("machine-detail")
    }

    @ViewBuilder
    private func node(_ m: MachineVm) -> some View {
        let allowed = model.projects.filter { $0.machines.isEmpty || $0.machines.contains(m.name) }
        VStack(alignment: .leading, spacing: Theme.S.section) {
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
                envPicker(m)
                Sep()
                Cell("Projects", value: allowed.count == model.projects.count ? "All projects"
                     : allowed.isEmpty ? "None" : allowed.map(\.name).joined(separator: ", "))
            }
            remove(m)
        }
        .region("node-detail")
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
        Button("Unpair \(m.name)", role: .destructive) { confirm = true }
            .buttonStyle(PillButtonStyle.pillDestructiveLarge)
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
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Group2 {
                Cell(machine.name, sub: [machine.os, machine.arch].filter { !$0.isEmpty }.joined(separator: " · "), bold: true)
            }
            Group2(head: "Environment") {
                ForEach(Array([("dev", "Dev"), ("staging", "Staging"), ("prod", "Prod")].enumerated()), id: \.offset) { i, e in
                    if i > 0 { Sep() }
                    Cell(e.1, action: { env = e.0 }) {
                        Image(systemName: "checkmark")
                            .font(.scaled(size: 14, weight: .semibold))
                            .foregroundStyle(Theme.text)
                            .opacity(env == e.0 ? 1 : 0)
                    }
                    .accessibilityIdentifier("env-\(e.0)")
                }
            }
            Group2(head: "Agents to install") {
                ForEach(Array(offered.enumerated()), id: \.offset) { i, h in
                    if i > 0 { Sep() }
                    ToggleCell(label: Fmt.harness(h), isOn: Binding(get: { on.contains(h) }, set: { if $0 { on.insert(h) } else { on.remove(h) } }))
                }
            }
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16) }
            HStack(spacing: 10) {
                Button("Reject") { decide("revoke") }
                    .buttonStyle(.pillDestructiveLarge)
                    .frame(maxWidth: Theme.mac ? nil : 120)
                    .accessibilityIdentifier("reject")
                if Theme.mac { Spacer() }
                Button("Approve and Add") { decide("approve") }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("approve-add")
            }
        }
        .region("approve-machine")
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
    @State private var copied = false


    /// The command in l2 with its pairing code in semibold white.
    private func highlighted(_ cmd: String, code: String) -> AttributedString {
        var a = AttributedString(cmd)
        a.foregroundColor = Theme.text2
        if !code.isEmpty, let r = a.range(of: code) {
            a[r].foregroundColor = Theme.text
            a[r].font = Theme.F.code.weight(.semibold)
        }
        return a
    }

    var body: some View {
        let cmd = code.map { os == 2 ? $0.windowsCommand : $0.command } ?? ""
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Picker("System", selection: $os) {
                ForEach(Array(PairOS.allCases.enumerated()), id: \.offset) { i, o in Text(o.rawValue).tag(i) }
            }
            .pickerStyle(.segmented)
            .labelsHidden()
            .accessibilityIdentifier("pair-os")
            VStack(alignment: .leading, spacing: 14) {
                Text(highlighted(cmd, code: code?.code ?? ""))
                    .font(Theme.F.code)
                    .lineSpacing(6)
                    .textSelection(.enabled)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .accessibilityIdentifier("command")
                Button {
                    Clipboard.copy(cmd)
                    model.haptic(.success)
                    copied = true
                    Task {
                        try? await Task.sleep(for: .seconds(1.5))
                        copied = false
                    }
                } label: {
                    Label(copied ? "Copied" : "Copy Command", systemImage: "checkmark")
                        .labelStyle(CopyLabel(check: copied))
                }
                .contentTransition(.opacity)
                .animation(.easeOut(duration: 0.15), value: copied)
                .font(.scaled(size: Theme.mac ? 13 : 15, weight: .medium))
                .foregroundStyle(Theme.text)
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 16)
            .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.group))
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16) }
        }
        .region("pair-command")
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

enum PairOS: String, CaseIterable {
    case mac = "Mac", linux = "Linux", windows = "Windows"
}

/// Add a Machine: the command, then approve the computer that shows up.
struct AddMachineSheet: View {
    @Environment(AppModel.self) private var model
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
                        HStack(spacing: 10) {
                            ProgressView().controlSize(.small)
                            Text("Waiting…").font(Theme.F.sub).foregroundStyle(Theme.text2)
                        }
                        .frame(maxWidth: .infinity)
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 8)
            }
            .scrollContentBackground(.hidden)
            .background(Theme.bg2.ignoresSafeArea())
            .navigationTitle("Add a Machine")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .sheetSize(520, 460)
        .onAppear { known = Set(fleet.machines.map(\.id)) }
        .onChange(of: fresh?.status) { _, s in
            if s == "approved" {
                model.haptic(.success)
                dismiss()
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

struct StepDots: View {
    let count: Int
    let current: Int

    var body: some View {
        HStack(spacing: 6) {
            ForEach(0..<count, id: \.self) { i in
                Capsule().fill(i == current ? Color.white : Theme.fill).frame(width: 24, height: 4)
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

/// "Copy Command", or "Copied" with a check for 1.5 s after a tap.
struct CopyLabel: LabelStyle {
    let check: Bool

    func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: 6) {
            if check { configuration.icon.font(.scaled(size: 13, weight: .semibold)) }
            configuration.title
        }
    }
}
