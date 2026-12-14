import ClientKit
import DesignSystem
import SwiftUI

/// Settings > Accounts' GitHub row (connectors D23). The GitHub sign-in writes the token the platform pushes with; it
/// is not a connection, so it is shown and removed here, never in Connections.
struct GitHubAccess: View {
    @Environment(AppModel.self) private var model
    let login: String
    /// Connect GitHub, offered when there is neither a sign-in nor a token.
    var connect: (() -> Void)?
    @State private var token = false
    @State private var confirm = false

    var body: some View {
        Group {
            if token {
                LabeledContent {
                    Button("Remove Access", role: .destructive) { confirm = true }
                        .accessibilityIdentifier("github-remove-access")
                } label: {
                    Text("GitHub")
                    Text(ConnectionWords.githubAccess(login: login))
                }
                .accessibilityIdentifier("github-access")
            } else if !login.isEmpty {
                LabeledContent("GitHub", value: login)
            } else if let connect {
                LabeledContent("GitHub") { Button("Connect") { connect() } }
            }
        }
        .confirmationDialog("Remove repository access?", isPresented: $confirm, titleVisibility: .visible) {
            Button("Remove Access", role: .destructive) { Task { await remove() } }
                .accessibilityIdentifier("github-remove-confirm")
        } message: {
            Text("Agents can no longer push with your GitHub token until you sign in with GitHub again.")
        }
        .task { await load() }
    }

    private func load() async {
        guard let client = model.client else { return }
        token = await loadCredentials(client).contains { $0.kind == "github_token" }
    }

    private func remove() async {
        let req = Protocol_V1_CredentialRevoke.with {
            $0.kind = "github_token"
            $0.name = "github"
            $0.delete = true
        }
        if await model.run(.credentialRevoke(req)) != nil {
            model.show("Repository access removed")
            await load()
        }
    }
}
