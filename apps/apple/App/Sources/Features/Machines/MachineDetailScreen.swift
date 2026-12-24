import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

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
                Group {
                    if m.status == "pending" {
                        WaitingMachine(machine: m).id(m.id)
                    } else if phonePage(m) {
                        #if os(iOS)
                            MachinePage(machine: m)
                        #endif
                    } else {
                        ScrollView {
                            Group {
                                if m.role == "capability" {
                                    node(m)
                                } else if details {
                                    computer(m, working: workByMachine(model, client)[m.id] ?? [])
                                } else {
                                    overview(
                                        m, working: workByMachine(model, client)[m.id] ?? [],
                                        desktops: DesktopWords.sorted(fleet.desktops.filter { $0.machine == m.id }))
                                }
                            }
                            .padding(.horizontal, Theme.S.edge)
                            .padding(.vertical, 8)
                            .frame(maxWidth: 720)
                            .frame(maxWidth: .infinity)
                        }
                    }
                }
                .screen()
                .navigationTitle(Theme.mac ? m.name : details ? "Details" : m.name)
                .inlineTitle()
                .navigationSubtitle(Theme.mac ? subtitle(m) : "")
            } else {
                EmptyState(title: "")
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        // Sign-ins, Hardware and Finish Setup draw nothing until the workers are read, so their own tasks never start.
        .task(id: "workers/\(id)") { await client.watchingWorkers() }
        .task(id: id) { await load() }
    }

    /// iPhone and iPad (not the iPad's desk) show a computer's picture page; Details, the Mac and nodes keep the lists.
    private func phonePage(_ m: MachineVm) -> Bool {
        #if os(iOS)
            return !details && !nav.desk && m.role != "capability"
        #else
            return false
        #endif
    }

    private func subtitle(_ m: MachineVm) -> String {
        switch m.role {
        case "capability": "Node · \(m.stateWord.lowercased())"
        case "coordinator": "Coordinator · \(m.stateWord.lowercased())"
        default: m.stateWord
        }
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

    private func decide(_ m: MachineVm, harnesses: [String], hostScripts: Bool? = nil, role: String = "") {
        Task {
            _ = await RealScreen.stepped(
                .machineDecide(
                    .with {
                        $0.machine = m.id
                        $0.decision = "update"
                        $0.harnesses = harnesses
                        if let hostScripts { $0.hostScripts = hostScripts }
                        $0.role = role
                    }), model: model)
        }
    }

    /// iPhone: the busiest desktop live on top, then Screen, Threads here, Agents and Details.
    @ViewBuilder
    private func overview(_ m: MachineVm, working: [ThreadVm], desktops: [DesktopVm]) -> some View {
        let top = desktops.first { $0.state == "ready" && $0.driver != "none" }
        let agents = m.harnesses.filter { $0 != "script" }.map(Fmt.harness)
        VStack(alignment: .leading, spacing: Theme.S.section) {
            StatusWords(m.online ? .running : .offline, [m.online ? "Online" : "Offline", Fmt.system(m.os)].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                .frame(maxWidth: .infinity)
            MachineSetup(machine: m.id)
            if let top {
                Button {
                    nav.open(.desktop(top.id))
                } label: {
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
                Cell(
                    "Threads here", sub: working.isEmpty ? "None now" : working.map(\.title).joined(separator: " \u{00B7} "),
                    action: { nav.open(.machineThreads(m.id)) }
                )
                .accessibilityIdentifier("machine-threads")
                Sep()
                Cell("Agents", sub: agents.isEmpty ? "None" : agents.joined(separator: " \u{00B7} "), action: { nav.open(.agents) })
            }
            Group2 {
                Cell(
                    "Details", sub: [Fmt.system(m.os), m.arch, m.version].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "),
                    action: { nav.open(.machineDetails(m.id)) }
                )
                .accessibilityIdentifier("machine-details")
            }
        }
        .region("machine-detail")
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
            Button {
                if screens { nav.open(.desktops(m.id)) }
            } label: {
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
            MachineSetup(machine: m.id)
            if screens {
                Group2 {
                    Cell(
                        "Screen", sub: screenLine(desktops.count, desktops.filter { $0.state == "ready" && $0.driver == "agent" }),
                        action: { nav.open(.desktops(m.id)) }
                    )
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
                // Off: it runs coordinators only, keeps the ones it hosts and hands its runs to the others.
                ToggleCell(
                    label: "Runs Threads",
                    isOn: Binding(
                        get: { m.role != "coordinator" },
                        set: {
                            decide(m, harnesses: m.harnesses, role: $0 ? (m.desktops ? "computer" : "code") : "coordinator")
                        }), id: "machine-runs-threads")
                Sep()
                Cell("Agents", value: m.harnesses.filter { $0 != "script" }.map(Fmt.harness).joined(separator: ", "))
                if !m.fingerprint.isEmpty {
                    Sep()
                    Cell("Fingerprint", value: m.fingerprint, mono: true).accessibilityIdentifier("machine-fingerprint")
                }
            }
            WorkerSettings(machine: m.id)
            MachineSignIns(machine: m.id)
            MachineHardware(machine: m.id)
            if !m.hostedProjects.isEmpty {
                Group2(head: "Coordinator For") {
                    ForEach(Array(m.hostedProjects.compactMap { model.project($0) }.enumerated()), id: \.element.id) { i, p in
                        if i > 0 { Sep() }
                        Cell(p.name).accessibilityIdentifier("machine-hosts")
                    }
                }
            }
            MachineProjects(machine: m)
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
                ToggleCell(
                    label: "Run Outside the Sandbox",
                    isOn: Binding(
                        get: { m.hostScripts },
                        set: {
                            decide(m, harnesses: [], hostScripts: $0)
                        }))
            }
            remove(m)
        }
        .region("machine-detail")
    }

    @ViewBuilder
    private func node(_ m: MachineVm) -> some View {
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
                        Cell(
                            "\(today ? Fmt.clock(r.atMs) : Fmt.dayTime(r.atMs)) · \(r.threadTitle)", value: callResult(r),
                            action: r.thread.isEmpty ? nil : { nav.open(.thread(r.thread)) }
                        )
                        .accessibilityIdentifier("node-call")
                    }
                }
            }
            Group2(head: "Access") {
                Cell("Projects", value: "All projects")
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
                        if await model.run(
                            .machineDecide(
                                .with {
                                    $0.machine = m.id
                                    $0.decision = "revoke"
                                })) != nil
                        {
                            nav.back()
                        }
                    }
                }
                .accessibilityIdentifier("remove-confirm")
            }
    }
}
