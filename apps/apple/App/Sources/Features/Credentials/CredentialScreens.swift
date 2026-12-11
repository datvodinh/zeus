import ClientKit
import DesignSystem
import SwiftUI

/// Credentials, accounts first; a list beside the detail on wide screens.
struct CredentialsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var creds: [Credential] = []
    @State private var loaded = false
    @State private var failed: String?
    @State private var query = ""
    @State private var add = false
    @State private var selection: String?

    var body: some View {
        let list = creds.filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
        let groups: [(String, [Credential])] = [
            ("Accounts", list.filter { $0.kind == "github_token" }), ("Credentials", list.filter { $0.kind != "github_token" })
        ].filter { !$0.1.isEmpty }
        let wide = !nav.compact
        let failure = failed.map { cause in
            Connectivity.shared.pathOK
                ? LoadFailure(title: "Couldn\u{2019}t load Credentials", cause: cause) { await reload() }
                : LoadFailure(title: "You\u{2019}re offline", cause: "", retry: { await reload() }, offline: true)
        }
        Loading(ready: loaded, failed: loaded ? nil : failure) {
            if creds.isEmpty {
                StateView(scene: .credentials, title: "No credentials yet", button: "Add Credential", buttonID: "add-credential") { add = true }
            } else if nav.desk {
                CredentialGroups(groups: groups) { await reload() }
            } else {
                content(groups: groups, list: list, wide: wide)
            }
        } skeleton: {
            CellsSkeleton(groups: [3, 2])
        }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle("Credentials")
        .inlineTitle()
        .connectionCapsule()
        .searchable(wide, text: $query)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    add = true
                } label: {
                    Label("Add Credential", systemImage: "plus")
                }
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

    private func content(groups: [(String, [Credential])], list: [Credential], wide: Bool) -> some View {
        HStack(spacing: 0) {
            List(selection: wide ? $selection : .constant(nil)) {
                ForEach(groups, id: \.0) { g in
                    Sec(g.0) {
                        ForEach(g.1, id: \.key) { c in
                            row(c).tag(c.key)
                        }
                    }
                }
            }
            .boardForm()
            .accessibilityIdentifier("credential-list")
            .frame(maxWidth: wide ? 330 : .infinity)
            if wide {
                if let cur = list.first(where: { $0.key == selection }) ?? list.first {
                    CredentialDetail(c: cur) { await reload() }
                        .frame(maxWidth: .infinity)
                } else {
                    Spacer()
                }
            }
        }
        .refreshable { await reload() }
    }

    @ViewBuilder
    private func row(_ c: Credential) -> some View {
        let live = c.liveLeases()
        let left = live.map(\.expiresMs).max().map { Fmt.minutesLeft($0) } ?? ""
        let label = HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: 2) {
                Text(c.name).font(Theme.mono(17)).lineLimit(1)
                Text("\(kindName[c.kind] ?? c.kind) · \(live.isEmpty ? "Not in use" : left.isEmpty ? "Leased to \(live.count)" : left)")
                    .font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1)
            }
            Spacer(minLength: 4)
            if nav.compact {
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
            }
        }
        .padding(.vertical, Theme.mac ? 4 : 6)
        .accessibilityIdentifier("credential-row")
        if nav.compact {
            Button {
                nav.open(.credential(c.key))
            } label: {
                label.frame(maxWidth: .infinity, alignment: .leading).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .foregroundStyle(Theme.text)
        } else {
            label
        }
    }

    private func reload() async {
        if model.debugState == "cold" { return }
        if model.debugState == "slow", !loaded { try? await Task.sleep(for: AppModel.slow) }
        if model.debugState == "error" {
            failed = "The server isn\u{2019}t responding."
            return
        }
        do {
            creds = try await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }).credentials
            loaded = true
            failed = nil
        } catch {
            if !loaded { failed = AppModel.cause(error) }
        }
    }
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
                Dots()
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
                Sec {
                    HStack(alignment: .firstTextBaseline) {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(c.name).font(.scaled(size: Theme.mac ? 15 : 20, weight: .semibold, design: .monospaced))
                            Text(
                                (kindName[c.kind] ?? c.kind)
                                    + (c.hint.isEmpty ? "" : " · ••••\(c.hint)")
                            )
                            .font(Theme.F.footnote).foregroundStyle(Theme.text2)
                        }
                        Spacer()
                        if !leases.isEmpty {
                            Button("Revoke All Leases", role: .destructive) { Task { await revoke() } }
                                .buttonStyle(.pill)
                                .accessibilityIdentifier("revoke-all")
                        }
                    }
                }
                if c.kind == "connection" { ConnectionSections(c: c, changed: changed) }
                Sec("Leases Now") {
                    if leases.isEmpty {
                        Text("Not in use")
                    } else {
                        ForEach(leases, id: \.run) { l in
                            let total = max(1, Double(l.expiresMs - l.issuedMs))
                            Meter(
                                label: [l.machineName, Fmt.harness(l.harness), l.threadTitle].filter { !$0.isEmpty }.joined(separator: " · "),
                                value: Fmt.minutesLeft(l.expiresMs, now: now), pct: Double(l.expiresMs - now) / total * 100)
                        }
                    }
                }
                .accessibilityIdentifier("leases")
                Sec("Who Can Use It") {
                    Button {
                        edit = true
                    } label: {
                        LabeledContent("Computers", value: c.machines.isEmpty ? "All" : c.machines.joined(separator: ", "))
                    }
                    .accessibilityIdentifier("scope-machines")
                    Button {
                        edit = true
                    } label: {
                        LabeledContent("Agents", value: c.agents.isEmpty ? "All" : c.agents.map(Fmt.harness).joined(separator: ", "))
                    }
                    Button {
                        edit = true
                    } label: {
                        LabeledContent("Lease Length", value: lengthLabel(c.leaseS))
                    }
                }
                .foregroundStyle(Theme.text)
            }
            .boardForm()
        }
        .region("credential-detail")
        .sheet(isPresented: $edit) {
            ScopeSheet(title: c.name, scope: Scope(machines: c.machines, agents: c.agents, leaseS: c.leaseS)) { s in
                edit = false
                Task { await save(machines: s.machines, agents: s.agents, leaseS: s.leaseS) }
            }
        }
    }

    private func revoke() async {
        if await model.run(
            .credentialRevoke(
                .with {
                    $0.kind = c.kind
                    $0.name = c.name
                })) != nil
        {
            model.show("Leases revoked")
            await changed()
        }
    }

    private func save(machines: [String], agents: [String], leaseS: Int32) async {
        let req = Protocol_V1_CredentialSet.with {
            $0.kind = c.kind
            $0.name = c.name
            $0.provider = c.provider
            $0.machines = machines
            $0.agents = agents
            $0.leaseS = leaseS
            // A connection is saved with its description, hosts and plain, or the broker refuses it; no values keeps
            // them all.
            $0.description_p = c.description_p
            $0.hosts = c.hosts
            $0.plain = c.plain
        }
        if await model.run(.credentialSet(req)) != nil { await changed() }
    }
}

struct Scope: Equatable {
    var machines: [String] = []
    var agents: [String] = []
    var leaseS: Int32 = 3600
}

/// Computers and agents that can lease a credential (empty = all), and the lease length.
struct ScopeFields: View {
    @Environment(Client.self) private var client
    @Binding var scope: Scope
    @State private var harnesses: [String] = []

    var body: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        Sec("Computers") {
            ForEach(machines, id: \.self) { m in
                Toggle(
                    m,
                    isOn: Binding(
                        get: { scope.machines.isEmpty || scope.machines.contains(m) },
                        set: { on in
                            scope.machines = toggle(scope.machines.isEmpty ? machines : scope.machines, m, on)
                        }))
            }
        }
        Sec("Agents") {
            ForEach(harnesses, id: \.self) { h in
                Toggle(
                    Fmt.harness(h),
                    isOn: Binding(
                        get: { scope.agents.isEmpty || scope.agents.contains(h) },
                        set: { on in
                            scope.agents = toggle(scope.agents.isEmpty ? harnesses : scope.agents, h, on)
                        }))
            }
        }
        Sec("Lease") {
            Picker("Lease Length", selection: Binding(get: { scope.leaseS == 0 ? 3600 : scope.leaseS }, set: { scope.leaseS = $0 })) {
                ForEach(leaseLengths, id: \.0) { Text($0.1).tag($0.0) }
            }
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
    // swiftlint:disable:next private_swiftui_state - seeded by the caller through the memberwise init
    @State var scope: Scope
    let save: (Scope) -> Void

    var body: some View {
        NavigationStack {
            Form { ScopeFields(scope: $scope) }
                .boardForm()
                .navigationTitle(title)
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                    ToolbarItem(placement: .confirmationAction) { Button("Save") { save(scope) } }
                }
        }
        .presentationDetents([.medium, .large])
        .sheetStyle()
        .sheetSize(480, 420)
    }
}
