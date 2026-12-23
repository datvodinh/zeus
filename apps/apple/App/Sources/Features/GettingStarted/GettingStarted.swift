import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct StartItem: Identifiable, Equatable {
    enum Key: String { case claim, passkey, computer, github, project }

    let key: Key
    let label: String
    let done: Bool
    var waits = false

    var id: String { key.rawValue }

    static func all(passkeys: Int, machines: Int, app: Bool, projects: Int) -> [Self] {
        [
            Self(key: .claim, label: "Claim the broker", done: true),
            Self(key: .passkey, label: "Add a passkey", done: passkeys > 0),
            Self(key: .computer, label: "Add a machine", done: machines > 0),
            Self(key: .github, label: "Add the GitHub App", done: app),
            Self(key: .project, label: "Start a project", done: projects > 0, waits: machines == 0 || !app)
        ]
    }
}

struct GettingStarted: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    #if os(macOS)
        @Environment(\.openSettings) private var openSettings
    #endif
    @AppStorage("gettingStarted") private var kept = ""
    @State private var seen: String?
    @State private var reach: Protocol_V1_Repositories?
    @State private var asked = false
    @State private var github = false

    var body: some View {
        let fleet = client.fleet()
        let app = reach.map { $0.app && !$0.repositories.isEmpty } ?? false
        let items = StartItem.all(
            passkeys: model.authState?.passkeys ?? 0, machines: fleet.machines.count { $0.status == "approved" }, app: app,
            projects: model.projects.count + model.archived.count)
        let loaded = fleet.loaded && asked
        let complete = loaded && items.allSatisfy(\.done)
        VStack(spacing: 0) {
            if loaded, (seen ?? kept).isEmpty { list(items) }
        }
        .onAppear { if seen == nil { seen = kept } }
        .onChange(of: complete, initial: true) { _, done in if done, kept.isEmpty { kept = "done" } }
        .task(id: client.connection == .open) { await load() }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .sheet(isPresented: $github) { GithubAppSheet(app: reach?.app ?? false) }
    }

    private func list(_ items: [StartItem]) -> some View {
        VStack(alignment: .leading, spacing: Kit.pick(10, pad: 8, mac: 7)) {
            HStack {
                Head("Getting started", bare: true).padding(.leading, Kit.pick(18, pad: 14, mac: 12))
                Spacer(minLength: 0)
                Button {
                    kept = "dismissed"
                    withAnimation(.settle) { seen = "dismissed" }
                } label: {
                    Image(systemName: "xmark")
                        .font(.system(size: Kit.pick(14, pad: 14, mac: 11), weight: .semibold))
                        .foregroundStyle(Theme.text3)
                        .frame(width: 32, height: 32)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.press)
                .accessibilityLabel("Dismiss")
                .accessibilityIdentifier("gs-dismiss")
            }
            Lined { ForEach(items) { row($0) } }.card()
        }
        .padding(.horizontal, 16)
        .padding(.top, 4)
        .padding(.bottom, 14)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("getting-started")
    }

    @ViewBuilder private func row(_ item: StartItem) -> some View {
        let line = HStack(spacing: 10) {
            Text(item.label)
                .words(.body)
                .foregroundStyle(item.done || item.waits ? Theme.text3 : Theme.text)
                .frame(maxWidth: .infinity, alignment: .leading)
            if item.done {
                Image(systemName: "checkmark")
                    .font(.system(size: CGFloat(Kit.pick(14, pad: 14, mac: 12)).grown, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
            } else {
                Chevron()
            }
        }
        .row(min: Kit.pick(50, pad: 46, mac: 34))
        if item.done {
            line.accessibilityElement(children: .combine).accessibilityValue("Done").accessibilityIdentifier("gs-\(item.id)")
        } else {
            Button {
                act(item.key)
            } label: {
                line
            }
            .buttonStyle(.row)
            .accessibilityIdentifier("gs-\(item.id)")
        }
    }

    private func act(_ key: StartItem.Key) {
        switch key {
        case .claim: break
        case .passkey:
            #if os(macOS)
                openSettings()
            #else
                nav.settingsPath = [.accounts]
                nav.account = true
            #endif
        case .computer: nav.addMachine = true
        case .github: github = true
        case .project: nav.newProject = true
        }
    }

    private func load() async {
        if let r = try? await client.call(.repositoryList(.init()), { if case .repositories(let x) = $0 { x } else { nil } }) { reach = r }
        if !Task.isCancelled { asked = true }
    }
}

struct GithubAppSheet: View {
    let app: Bool

    var body: some View {
        SheetPage("GitHub App", width: 460) {
            VStack(alignment: .leading, spacing: 14) {
                Text(
                    app
                        ? "The App is made. Install it where your projects live."
                        : "Projects keep their work in GitHub repositories, through an App you own."
                )
                .words(.body)
                .foregroundStyle(Theme.text)
                if app {
                    GithubAppInstall()
                } else {
                    Text("Whoever runs the broker adds it on its server:").words(.sub).foregroundStyle(Theme.text2)
                    CommandBox(text: GithubApp.configure, copies: true, id: "github-app-command")
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, Kit.pick(4, pad: 4, mac: 4))
        }
        .region("github-app-sheet")
    }
}
