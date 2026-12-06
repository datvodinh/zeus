import ClientKit
import DesignSystem
import SwiftUI

/// GitHub in the connect step: connected through the broker's GitHub app, or a pasted token when it has none.
struct GitHubRow: View {
    @Environment(AppModel.self) private var model
    let connected: Bool
    let changed: () async -> Void
    @State private var sheet = false

    var body: some View {
        Group2 {
            Cell("GitHub", sub: "Repos and pull requests") {
                if connected {
                    SignedInMark().accessibilityIdentifier("connected")
                } else {
                    Button("Connect") {
                        if model.authState?.providers.github == true { Task { await connectGitHub() } } else { sheet = true }
                    }
                    .buttonStyle(.pillPrimary)
                    .accessibilityIdentifier("connect-github")
                }
            }
            .frame(minHeight: 66)
        }
        .region("github-row")
        .sheet(isPresented: $sheet) {
            TokenSheet {
                sheet = false
                Task { await changed() }
            }
        }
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
