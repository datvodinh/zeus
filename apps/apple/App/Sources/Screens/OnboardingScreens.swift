import ClientKit
import SwiftUI

/// First run after sign-in: Connect AI, Pair a Computer, then New Project.
struct OnboardingFlow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var step = 0

    var body: some View {
        switch step {
        case 0: ConnectScreen { step = 1 }
        case 1: PairScreen(back: { step = 0 }, next: { step = 2 })
        default:
            OnboardingPage(title: "New Project", id: "new-project-sheet") {
                NewProjectFields { id in Task { await done(id) } }
            } foot: {
                Button("Back") { step = 1 }.buttonStyle(.pillLarge)
                Spacer()
            }
        }
    }

    private func done(_ project: String) async {
        if var s = model.settings {
            s.onboarded = true
            await model.saveSettings(s)
        }
        await model.loadProjects()
        nav.select(.chat(project))
    }
}

/// Connect: subscriptions first (Claude token; ChatGPT signs in per machine), an API key as the fallback, then GitHub.
struct ConnectScreen: View {
    @Environment(Client.self) private var client
    let next: () -> Void
    @State private var creds: [Credential] = []

    var body: some View {
        OnboardingPage(title: "Connect", id: "connect") {
            ConnectGroups(creds: creds) { creds = await loadCredentials(client) }
        } foot: {
            Spacer()
            Button("Continue", action: next).buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("continue")
        }
        .task { creds = await loadCredentials(client) }
    }
}

struct ConnectGroups: View {
    @Environment(AppModel.self) private var model
    let creds: [Credential]
    let changed: () async -> Void
    @State private var sheet: String?

    var body: some View {
        let has = { (k: String) in creds.contains { $0.kind == k } }
        VStack(spacing: 14) {
            Group2(head: "Subscriptions") {
                Cell("Claude") { has("claude_token") ? AnyView(connected) : AnyView(add("claude", "add-claude")) }
                    .accessibilityIdentifier("claude")
                Sep()
                Cell("ChatGPT", value: "Per machine")
            }
            Group2(head: "Fallback") {
                Cell("API key") { has("api_key") ? AnyView(connected) : AnyView(add("key", "add-key")) }
                    .accessibilityIdentifier("api-key")
            }
            Group2 {
                Cell("GitHub") {
                    if has("github_token") {
                        AnyView(connected)
                    } else if model.authState?.providers.github == true {
                        AnyView(Button("Connect") { Task { await connectGitHub() } }.buttonStyle(.pill).accessibilityIdentifier("connect-github"))
                    } else {
                        AnyView(add("github", "connect-github"))
                    }
                }
                .accessibilityIdentifier("github-row")
            }
        }
        .sheet(item: Binding(get: { sheet.map(SheetID.init) }, set: { sheet = $0?.id })) { s in
            switch s.id {
            case "key":
                AddCredentialSheet(initialKind: "api_key") { _ in
                    sheet = nil
                    Task { await changed() }
                }
            default:
                TokenSheet(title: s.id == "claude" ? "Claude" : "GitHub", kind: s.id == "claude" ? "claude_token" : "github_token") {
                    sheet = nil
                    Task { await changed() }
                }
            }
        }
    }

    private var connected: some View {
        HStack(spacing: 6) {
            Text("Connected")
            Image(systemName: "checkmark")
        }
        .foregroundStyle(Theme.text2)
        .accessibilityIdentifier("connected")
    }

    private func add(_ s: String, _ id: String) -> some View {
        Button("Add…") { sheet = s }.buttonStyle(.pill).accessibilityIdentifier(id)
    }

    private func connectGitHub() async {
        do {
            try await OAuth.signIn("github", model: model, connect: true)
            await changed()
        } catch {
            model.show(error.localizedDescription)
        }
    }
}

private struct SheetID: Identifiable {
    let id: String
}

/// Paste a token: `claude setup-token`, or a GitHub token when the broker has no GitHub app.
struct TokenSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let title: String
    let kind: String
    let saved: () -> Void
    @State private var value = ""
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        NavigationStack {
            Form {
                SecureField(kind == "claude_token" ? "claude setup-token" : "Token", text: $value)
                    .font(.system(.body, design: .monospaced))
                    .accessibilityIdentifier("token")
                if !err.isEmpty { Text(err).foregroundStyle(Theme.danger) }
            }
            .formStyle(.grouped)
            .navigationTitle(title)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Save") { Task { await save() } }
                        .disabled(busy || value.trimmingCharacters(in: .whitespaces).isEmpty)
                        .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.medium])
        .frame(minWidth: 440, minHeight: 220)
    }

    private func save() async {
        busy = true
        defer { busy = false }
        guard let client = model.client else { return }
        do {
            try await client.send(.credentialSet(.with { $0.kind = kind; $0.value = value.trimmingCharacters(in: .whitespaces) }))
            model.show("\(title) connected")
            saved()
        } catch {
            err = error.localizedDescription
        }
    }
}

/// Pair a Computer: the command and its code, waiting for the machine, then approving it.
struct PairScreen: View {
    @Environment(Client.self) private var client
    let back: () -> Void
    let next: () -> Void

    var body: some View {
        let fleet = client.fleet()
        let approved = fleet.machines.filter { $0.status == "approved" }
        let pending = fleet.machines.first { $0.status == "pending" }
        OnboardingPage(title: "Pair a Computer", id: "pair") {
            if !approved.isEmpty {
                Group2 {
                    ForEach(approved) { m in
                        Cell(m.name) { Image(systemName: "checkmark") }
                    }
                }
            }
            if let pending {
                ApproveMachine(machine: pending)
            } else {
                PairCommand()
            }
        } foot: {
            Button("Back", action: back).buttonStyle(.pillLarge)
            Spacer()
            if approved.isEmpty {
                Button("Pair Later", action: next).buttonStyle(.pillLarge).accessibilityIdentifier("pair-later")
            }
            Button("Continue", action: next)
                .buttonStyle(.pillPrimaryLarge)
                .disabled(approved.isEmpty)
                .accessibilityIdentifier("continue")
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

/// New Project: name, repositories, machines and environment.
struct NewProjectFields: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let created: (String) -> Void
    @State private var name = ""
    @State private var repos: [String] = []
    @State private var picked: Set<String> = []
    @State private var machine = "all"
    @State private var env = "dev"
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" }
        VStack(spacing: 14) {
            Group2 {
                Cell("Name") {
                    TextField("", text: $name)
                        .multilineTextAlignment(.trailing)
                        .onSubmit(create)
                        .accessibilityIdentifier("project-name")
                }
            }
            if !repos.isEmpty {
                Group2(head: "Repositories") {
                    ForEach(Array(repos.enumerated()), id: \.element) { i, r in
                        if i > 0 { Sep() }
                        Button {
                            if picked.contains(r) { picked.remove(r) } else { picked.insert(r) }
                        } label: {
                            Cell(r) { Image(systemName: picked.contains(r) ? "checkmark" : "").frame(width: 16) }
                        }
                        .buttonStyle(.plain)
                        .accessibilityAddTraits(picked.contains(r) ? .isSelected : [])
                        .accessibilityIdentifier("repo")
                    }
                }
            }
            Group2 {
                Cell("Machines") {
                    Picker("Machines", selection: $machine) {
                        Text("All").tag("all")
                        ForEach(machines) { Text($0.name).tag($0.id) }
                    }
                    .labelsHidden()
                }
                Sep()
                Cell("Environment") {
                    Picker("Environment", selection: $env) {
                        Text("Dev").tag("dev")
                        Text("Staging").tag("staging")
                        Text("Prod").tag("prod")
                    }
                    .labelsHidden()
                    .accessibilityIdentifier("project-env")
                }
            }
            if !err.isEmpty { Text(err).foregroundStyle(Theme.danger) }
            HStack {
                Spacer()
                Button("Create Project", action: create)
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(busy || name.trimmingCharacters(in: .whitespaces).isEmpty)
                    .accessibilityIdentifier("create-project")
            }
        }
        .task {
            if let r = try? await client.call(.repoList(.init()), { if case .repos(let x) = $0 { x } else { nil } }) { repos = r.repos }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func create() {
        let n = name.trimmingCharacters(in: .whitespaces)
        guard !n.isEmpty, !busy else { return }
        busy = true
        err = ""
        Task {
            defer { busy = false }
            do {
                let r = try await client.call(.projectCreate(.with {
                    $0.name = n
                    $0.repos = repos.filter(picked.contains)
                    $0.machines = machine == "all" ? [] : [machine]
                    $0.env = env
                }), { if case .project(let x) = $0 { x } else { nil } })
                await model.loadProjects()
                created(r.project.id)
            } catch {
                err = error.localizedDescription
            }
        }
    }
}

struct NewProjectSheet: View {
    @Environment(\.dismiss) private var dismiss
    let created: (String) -> Void

    var body: some View {
        NavigationStack {
            ScrollView {
                NewProjectFields(created: created).padding(20)
            }
            .navigationTitle("New Project")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
            }
        }
        .accessibilityIdentifier("new-project-sheet")
        .presentationDetents([.medium, .large])
        .frame(minWidth: 520, minHeight: 420)
    }
}
