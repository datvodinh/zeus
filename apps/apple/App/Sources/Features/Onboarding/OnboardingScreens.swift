import ClientKit
import DesignSystem
import SwiftUI

/// First run after sign-in, on iPhone, iPad and the Mac: Add a Passkey when the owner has none, where agents sign in,
/// Pair a Computer, then New Project. Sign in is step 1 of 5.
struct OnboardingFlow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var step: Int?
    @State private var draft = ProjectDraft()
    @FocusState private var typing: Bool

    /// An owner with no passkey and no recovery codes owes the passkey step (a passkey claim has done it).
    private var owesPasskey: Bool {
        guard case .signedIn(let st) = model.phase else { return false }
        return st.passkeys == 0 && (st.recoveryCodes ?? 0) == 0
    }

    var body: some View {
        let now = step ?? (owesPasskey ? -1 : 0)
        page(now).environment(\.onboardingStep, now + 3)
            .onAppear { if step == nil { step = now } }
    }

    @ViewBuilder
    private func page(_ now: Int) -> some View {
        switch now {
        case -1: AddPasskeyScreen { step = 0 }
        case 0: ConnectScreen { step = 1 }
        case 1: PairScreen(back: { step = 0 }, next: { step = 2 }, skip: later)
        default:
            OnboardingPage(
                title: "New Project", id: "new-project-sheet", back: { step = 1 }, skip: "Skip", onSkip: later, plainSkip: true,
                inline: true, pinned: true, fixed: true
            ) {
                ProjectForm(draft: draft, create: create, typing: $typing, top: 4)
                    .padding(.horizontal, -Theme.S.edge)
            } foot: {
                MacStepNav(back: { step = 1 }, skip: later)
                CreateStatus(failed: draft.failed)
                CreateButton(draft: draft, create: create)
            }
        }
    }

    private func create() {
        draft.create(model) { id in Task { await done(id) } }
    }

    /// Skip on Pair or New Project: onboarding ends with no project, and Getting started keeps what is left.
    private func later() {
        Task { await done(nil) }
    }

    private func done(_ project: String?) async {
        if var s = model.settings {
            s.onboarded = true
            await model.saveSettings(s)
        }
        await model.loadProjects()
        if let project { nav.select(.chat(project)) }
    }
}

/// Where agents sign in: on your workers, never here. The app keeps no sign-in and no key for a model, so this step
/// only says what to do after a worker is added, and offers GitHub.
struct ConnectScreen: View {
    @Environment(Client.self) private var client
    let next: () -> Void
    @State private var creds: [Credential] = []

    var body: some View {
        OnboardingPage(title: "Agents sign in on your workers", id: "connect") {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                VStack(alignment: .leading, spacing: 12) {
                    let claude = Text(verbatim: "claude").font(Theme.F.monoBody)
                    let codex = Text(verbatim: "codex login").font(Theme.F.monoBody)
                    Text(
                        """
                        After you add a worker, sign each agent in on that computer: run its own sign-in there, for example \(claude) or \(codex). \
                        You can also set the agent\u{2019}s key in the environment the worker\u{2019}s daemon runs in.
                        """)
                    Text("The worker\u{2019}s page then shows the agent under Signed in. A sign-in stays on its worker.")
                }
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 4)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("connect-how")
                GitHubRow(connected: creds.contains { $0.kind == "github_token" }) { creds = await loadCredentials(client) }
            }
        } foot: {
            Button("Continue", action: next)
                .buttonStyle(.pillPrimaryLarge)
                .accessibilityIdentifier("continue")
        }
        .task { creds = await loadCredentials(client) }
    }
}

/// Paste a GitHub token when the broker has no GitHub app.
struct TokenSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let saved: () -> Void
    @State private var value = ""
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        NavigationStack {
            Form {
                SecureField("", text: $value, prompt: Text("Token").foregroundStyle(Theme.text3))
                    .font(Theme.F.monoBody)
                    .accessibilityLabel("Token")
                    .accessibilityIdentifier("github-token")
                if !err.isEmpty { Text(err).foregroundStyle(Theme.danger) }
            }
            .boardForm()
            .navigationTitle("GitHub")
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
                        $0.kind = "github_token"
                        $0.value = value.trimmingCharacters(in: .whitespaces)
                    }))
            model.show("GitHub connected")
            saved()
        } catch {
            err = error.localizedDescription
        }
    }
}
