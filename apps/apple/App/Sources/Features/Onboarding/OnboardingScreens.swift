import ClientKit
import DesignSystem
import SwiftUI

/// First run after sign-in: Connect AI, Pair a Computer, then New Project.
struct OnboardingFlow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var step = 0
    @State private var draft = ProjectDraft()
    @FocusState private var typing: Bool

    var body: some View {
        switch step {
        case 0: ConnectScreen { step = 1 }
        case 1: PairScreen(back: { step = 0 }, next: { step = 2 })
        default:
            OnboardingPage(title: "New Project", id: "new-project-sheet", back: { step = 1 }, inline: true, pinned: true, fixed: true) {
                ProjectForm(draft: draft, create: create, typing: $typing, top: 4)
                    .padding(.horizontal, -Theme.S.edge)
            } foot: {
                CreateStatus(failed: draft.failed)
                CreateButton(draft: draft, create: create)
            }
        }
    }

    private func create() {
        draft.create(model) { id in Task { await done(id) } }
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
        OnboardingPage(title: "Connect AI", id: "connect", skip: "Skip", onSkip: next, plainSkip: true, inline: true) {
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

    private static let rows = [
        ("claude-code", "Claude subscription or API key"), ("codex", "ChatGPT or API key"),
        ("opencode", "Any provider"), ("grok-build", "Grok or API key"), ("gemini-cli", "Google API key")
    ]

    var body: some View {
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Group2 {
                ForEach(Array(Self.rows.enumerated()), id: \.offset) { i, r in
                    if i > 0 { Sep() }
                    let l = client.logins[r.0]
                    Cell(Fmt.harness(r.0), sub: l.map { SignIn.signedIn($0) ? SignIn.summary($0) : r.1 } ?? r.1) {
                        if SignIn.signedIn(l) {
                            SignedInMark().accessibilityIdentifier("connected")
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
                Cell("GitHub", sub: "Repos and pull requests") {
                    if has("github_token") {
                        SignedInMark().accessibilityIdentifier("connected")
                    } else {
                        Button("Connect") {
                            if model.authState?.providers.github == true { Task { await connectGitHub() } } else { sheet = "github" }
                        }
                        .buttonStyle(.pillPrimary)
                        .accessibilityIdentifier("connect-github")
                    }
                }
                .frame(minHeight: 66)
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
            try await client.send(
                .credentialSet(
                    .with {
                        $0.kind = kind
                        $0.value = value.trimmingCharacters(in: .whitespaces)
                    }))
            model.show("\(title) connected")
            saved()
        } catch {
            err = error.localizedDescription
        }
    }
}
