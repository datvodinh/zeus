import ClientKit
import SwiftUI

/// First run after sign-in: Connect AI, Pair a Computer, then New Project.
struct OnboardingFlow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var step = 0
    @State private var draft = ProjectDraft()

    var body: some View {
        switch step {
        case 0: ConnectScreen { step = 1 }
        case 1: PairScreen(back: { step = 0 }, next: { step = 2 })
        default:
            OnboardingPage(title: "New Project", id: "new-project-sheet", back: { step = 1 }) {
                NewProjectFields(draft: $draft) { id in Task { await done(id) } }
            } foot: {
                Button("Create Project") { draft.submit += 1 }
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(!draft.ready)
                    .accessibilityIdentifier("create-project")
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

/// Connect AI: a row per harness, each signing in the way its CLI does (design system 35); Continue once one works.
struct ConnectScreen: View {
    @Environment(Client.self) private var client
    let next: () -> Void
    @State private var creds: [Credential] = []

    var body: some View {
        OnboardingPage(title: "Connect AI", id: "connect", skip: "Skip", onSkip: next) {
            ConnectGroups(creds: creds) { creds = await loadCredentials(client) }
        } foot: {
            Button("Continue", action: next)
                .buttonStyle(.pillPrimaryLarge)
                .disabled(!client.logins.values.contains { $0.state == "ok" })
                .accessibilityIdentifier("continue")
        }
        .task { creds = await loadCredentials(client) }
    }
}

struct ConnectGroups: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let creds: [Credential]
    let changed: () async -> Void
    @State private var sheet: String?
    @State private var signIn: String?

    private static let rows = [("claude-code", "Claude subscription or API key"), ("codex", "ChatGPT or API key"),
                               ("opencode", "Any provider"), ("grok-build", "Grok or API key"), ("gemini-cli", "Google API key")]

    var body: some View {
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Group2 {
                ForEach(Array(Self.rows.enumerated()), id: \.offset) { i, r in
                    if i > 0 { Sep() }
                    let l = client.logins[r.0]
                    Cell(Fmt.harness(r.0), sub: l.map { SignIn.signedIn($0) ? SignIn.summary($0) : r.1 } ?? r.1) {
                        if SignIn.signedIn(l) {
                            Label("Signed in", systemImage: "checkmark")
                                .font(.scaled(size: 16))
                                .foregroundStyle(Theme.text2)
                                .accessibilityIdentifier("connected")
                        } else {
                            Button(r.0 == "gemini-cli" ? "Add Key" : "Sign In") { signIn = r.0 }
                                .buttonStyle(.pillPrimary)
                                .accessibilityIdentifier("connect-\(r.0)")
                        }
                    }
                    .frame(minHeight: 66)
                }
            }
            .region("connect-ai")
            .sheet(item: Binding(get: { signIn.map(SheetID.init) }, set: { signIn = $0?.id })) { s in
                SignInSheet(harness: s.id)
            }
            Group2 {
                if has("github_token") {
                    Cell("GitHub") { connected }
                } else if model.authState?.providers.github == true {
                    Cell("GitHub", action: { Task { await connectGitHub() } }) { EmptyView() }
                        .accessibilityIdentifier("connect-github")
                } else {
                    Cell("GitHub", action: { sheet = "github" }) { EmptyView() }
                        .accessibilityIdentifier("connect-github")
                }
            }
            .region("github-row")
        }
        .task { _ = try? await client.loadLogins() }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .sheet(item: Binding(get: { sheet.map(SheetID.init) }, set: { sheet = $0?.id })) { _ in
            TokenSheet(title: "GitHub", kind: "github_token") {
                sheet = nil
                Task { await changed() }
            }
        }
    }

    private func has(_ kind: String) -> Bool { creds.contains { $0.kind == kind } }

    private var connected: some View {
        HStack(spacing: 5) {
            Text("Connected").font(Theme.F.sub)
            if Theme.mac { Image(systemName: "checkmark").font(.scaled(size: 11, weight: .semibold)) }
        }
        .foregroundStyle(Theme.text2)
        .accessibilityIdentifier("connected")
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

/// Paste a GitHub token when the broker has no GitHub app.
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
                SecureField("", text: $value, prompt: Text(kind == "claude_token" ? "claude setup-token" : "Token").foregroundStyle(Theme.text3))
                    .font(Theme.F.monoBody)
                    .accessibilityLabel(kind == "claude_token" ? "claude setup-token" : "Token")
                    .accessibilityIdentifier(kind == "claude_token" ? "token" : "github-token")
                if !err.isEmpty { Text(err).foregroundStyle(Theme.danger) }
            }
            .boardForm()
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
        .sheetStyle()
        .sheetSize(440, 220)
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
        OnboardingPage(title: "Pair a Computer", id: "pair", back: back) {
            if !approved.isEmpty {
                Group2 {
                    ForEach(Array(approved.enumerated()), id: \.element.id) { i, m in
                        if i > 0 { Sep() }
                        Cell(m.name) { Image(systemName: "checkmark").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text) }
                    }
                }
            }
            if let pending {
                ApproveMachine(machine: pending)
            } else {
                PairCommand()
            }
        } foot: {
            if approved.isEmpty, pending == nil {
                HStack(spacing: 10) {
                    ProgressView().controlSize(.small)
                    Text("Waiting…").font(Theme.F.sub).foregroundStyle(Theme.text2)
                }
                .frame(maxWidth: Theme.mac ? nil : .infinity)
                .padding(.bottom, Theme.mac ? 0 : 8)
            }
            if approved.isEmpty {
                Button("Pair Later", action: next).buttonStyle(.pillLarge).accessibilityIdentifier("pair-later")
            } else {
                Button("Continue", action: next)
                    .buttonStyle(.pillPrimaryLarge)
                    .accessibilityIdentifier("continue")
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

/// What New Project collects; the container's button bumps `submit` to create it.
struct ProjectDraft {
    var name = ""
    var submit = 0
    var busy = false
    var ready: Bool { !busy && !name.trimmingCharacters(in: .whitespaces).isEmpty }
}

/// New Project: name, repositories, machines and environment.
struct NewProjectFields: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Binding var draft: ProjectDraft
    let created: (String) -> Void
    @State private var repos: [String] = []
    @State private var picked: Set<String> = []
    @State private var machine = "all"
    @State private var env = "dev"
    @State private var look = ""
    @State private var tone = "1"
    @State private var err = ""

    var body: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" }
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Group2 {
                Cell("Name") {
                    TextField("", text: $draft.name, prompt: Text("Name").foregroundStyle(Theme.text3))
                        .textFieldStyle(.plain)
                        .font(Theme.F.body)
                        .foregroundStyle(Theme.text)
                        .multilineTextAlignment(.trailing)
                        .frame(maxWidth: .infinity)
                        .autocorrectionDisabled()
                        #if os(iOS)
                        .textInputAutocapitalization(.words)
                        #endif
                        .onSubmit(create)
                        .accessibilityLabel("Name")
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
                            Cell(r) {
                                Image(systemName: "checkmark")
                                    .font(.scaled(size: 14, weight: .semibold))
                                    .foregroundStyle(Theme.text)
                                    .opacity(picked.contains(r) ? 1 : 0)
                            }
                        }
                        .buttonStyle(.plain)
                        .accessibilityAddTraits(picked.contains(r) ? .isSelected : [])
                        .accessibilityIdentifier("repo")
                    }
                }
            }
            Group2 {
                PickCell(label: "Machines", selection: $machine, options: [("all", "All")] + machines.map { ($0.id, $0.name) })
                Sep()
                PickCell(label: "Environment", selection: $env, options: [("dev", "Dev"), ("staging", "Staging"), ("prod", "Prod")],
                         id: "project-env")
            }
            Group2(head: "Mascot") {
                MascotPicker(look: $look, tone: $tone)
            }
            if !err.isEmpty { Text(err).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16) }
        }
        .onChange(of: draft.submit) { _, _ in create() }
        .task {
            if let r = try? await client.call(.repoList(.init()), { if case .repos(let x) = $0 { x } else { nil } }) { repos = r.repos }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func create() {
        let n = draft.name.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !n.isEmpty, !draft.busy else { return }
        draft.busy = true
        err = ""
        Task {
            defer { draft.busy = false }
            do {
                let r = try await client.call(.projectCreate(.with {
                    $0.name = n
                    $0.repos = repos.filter(picked.contains)
                    $0.machines = machine == "all" ? [] : [machine]
                    $0.env = env
                    if !look.isEmpty { $0.avatar = "\(look)-\(tone)" }
                }), { if case .project(let x) = $0 { x } else { nil } })
                await model.loadProjects()
                created(r.project.id)
            } catch {
                err = error.localizedDescription
            }
        }
    }
}

/// New Project as a sheet: close and confirm on the glass (iPhone), Cancel and Create Project (Mac).
struct NewProjectSheet: View {
    @Environment(\.dismiss) private var dismiss
    let created: (String) -> Void
    @State private var draft = ProjectDraft()
    @State private var height: CGFloat = 360

    var body: some View {
        NavigationStack {
            ScrollView {
                NewProjectFields(draft: $draft, created: created)
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.top, 8)
                    .padding(.bottom, 20)
                    .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
                if Theme.mac {
                    HStack(spacing: 10) {
                        Spacer()
                        Button("Cancel") { dismiss() }.buttonStyle(.pill)
                        Button("Create Project") { draft.submit += 1 }
                            .buttonStyle(.pillPrimary)
                            .disabled(!draft.ready)
                            .accessibilityIdentifier("create-project")
                    }
                    .padding(Theme.S.edge)
                }
            }
            .scrollContentBackground(.hidden)
            .background(Theme.bg2.ignoresSafeArea())
            .navigationTitle("New Project")
            .inlineTitle()
            .toolbar {
                if !Theme.mac {
                    ToolbarItem(placement: .cancellationAction) {
                        Button { dismiss() } label: { Image(systemName: "xmark") }.accessibilityLabel("Cancel")
                    }
                    ToolbarItem(placement: .confirmationAction) {
                        Button { draft.submit += 1 } label: { Image(systemName: "checkmark") }
                            .disabled(!draft.ready)
                            .accessibilityLabel("Create Project")
                            .accessibilityIdentifier("create-project")
                    }
                }
            }
        }
        .frame(idealHeight: height + 64)
        .region("new-project-sheet")
        .presentationDetents([.large])
        .presentationSizing(.form.fitted(horizontal: false, vertical: true))
        .sheetStyle()
        .sheetSize(520, 420)
    }
}
