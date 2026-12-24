import ClientKit
import DesignSystem
import SwiftUI

enum GithubApp {
    static let configure = "mise run configure --github-app"
}

struct GithubAppAccess: View {
    @Environment(Client.self) private var client
    @Environment(\.scenePhase) private var phase
    @Environment(\.openURL) private var openURL
    let back: () async -> Void
    @State private var url: URL?
    @State private var asked = false
    @State private var away = false

    var body: some View {
        Group {
            if let url {
                Button {
                    away = true
                    openURL(url)
                } label: {
                    Text("Missing one? \(Text("Give the GitHub App access").foregroundStyle(Theme.text).underline())")
                }
                .buttonStyle(.press)
                .accessibilityIdentifier("repo-access")
            } else if asked {
                Text("Missing one? The broker\u{2019}s owner gives the GitHub App access to it.")
            } else {
                Color.clear.frame(height: 1)
            }
        }
        .words(.sub)
        .foregroundStyle(Theme.text3)
        .multilineTextAlignment(.leading)
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, Kit.now.rowSide)
        .task {
            url = await client.auth.githubInstall()
            asked = true
        }
        .onChange(of: phase) { _, now in
            guard now == .active, away else { return }
            away = false
            Task { await back() }
        }
    }
}

struct GithubAppInstall: View {
    @Environment(Client.self) private var client
    @Environment(\.openURL) private var openURL
    @State private var url: URL?
    @State private var asked = false

    var body: some View {
        ZStack {
            if let url {
                Button("Install on GitHub") { openURL(url) }
                    .buttonStyle(.main.wide)
                    .accessibilityIdentifier("install-github-app")
            } else if asked {
                Note("The broker\u{2019}s owner adds the App.")
            }
        }
        .task {
            url = await client.auth.githubInstall()
            asked = true
        }
    }
}
