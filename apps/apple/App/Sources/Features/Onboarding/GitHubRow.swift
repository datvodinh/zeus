import ClientKit
import DesignSystem
import SwiftUI

/// GitHub in the connect step: the broker's GitHub App and the repositories it reaches, from `repository.list`.
/// Whoever runs the broker adds the App; the owner connects nothing here and nothing is stored.
struct GitHubRow: View {
    @Environment(Client.self) private var client
    @State private var reach: Protocol_V1_Repositories?

    var body: some View {
        Group2 {
            if let reach {
                if reach.app {
                    let n = reach.repositories.count
                    Cell("GitHub App", sub: "Repos and pull requests") {
                        HStack(spacing: 6) {
                            Image(systemName: "checkmark").font(.scaled(size: 13, weight: .semibold)).accessibilityHidden(true)
                            Text("Connected \u{00B7} \(n) \(n == 1 ? "repository" : "repositories")")
                        }
                        .font(.scaled(size: 16))
                        .foregroundStyle(Theme.text2)
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("connected")
                    }
                    .frame(minHeight: 66)
                } else {
                    noApp
                }
            }
        }
        .region("github-row")
        .task {
            reach = try? await client.call(.repositoryList(.init()), { if case .repositories(let x) = $0 { x } else { nil } })
        }
    }

    private var noApp: some View {
        VStack(alignment: .leading, spacing: 2) {
            Text("This broker has no GitHub App.").font(.scaled(size: 19)).foregroundStyle(Theme.text)
            let command = Text(verbatim: GettingStarted.configure).font(Theme.F.monoBody)
            Text("Whoever runs the broker adds the App on its server with \(command).")
                .font(.scaled(size: 16)).foregroundStyle(Theme.text2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, Theme.S.cell)
        .padding(.vertical, 10)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("no-github-app")
    }
}
