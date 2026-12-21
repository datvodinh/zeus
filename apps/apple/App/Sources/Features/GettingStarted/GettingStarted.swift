import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One item of Getting started: what it is, whether it is done, and whether it waits on the items before it.
struct StartItem: Identifiable, Equatable {
    enum Key: String { case claim, passkey, computer, github, project }
    let key: Key
    let label: String
    let done: Bool
    var waits = false
    var id: String { key.rawValue }

    /// The five items, in onboarding's order, from what the app already knows. Signing in means the broker was claimed.
    static func all(passkeys: Int, computers: Int, app: Bool, projects: Int) -> [Self] {
        [
            Self(key: .claim, label: "Claim the broker", done: true),
            Self(key: .passkey, label: "Add a passkey", done: passkeys > 0),
            Self(key: .computer, label: "Pair a computer", done: computers > 0),
            Self(key: .github, label: "Add the GitHub App", done: app),
            Self(key: .project, label: "Create a project", done: projects > 0, waits: computers == 0 || !app)
        ]
    }
}

/// Getting started (guided-onboarding D4): the first run's five items at the head of the Inbox and, on a desk, under
/// the welcome, each undone one with its one action, until every item is done or the owner dismisses it. The visit
/// that completes it shows it ticked; the next does not. Dismissal is kept on this device, as the web keeps it.
struct GettingStarted: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    #if os(macOS)
        @Environment(\.openSettings) private var openSettings
    #endif
    @AppStorage("gettingStarted") private var kept = ""
    @State private var seen: String?
    @State private var app: Bool?
    @State private var command = false
    @State private var addMachine = false

    static let configure = "mise run configure --github-app"

    var body: some View {
        let fleet = client.fleet()
        let items = StartItem.all(
            passkeys: model.authState?.passkeys ?? 0,
            computers: fleet.machines.filter { $0.status == "approved" }.count,
            app: app ?? false, projects: model.projects.count)
        let loaded = fleet.loaded && app != nil
        let complete = loaded && items.allSatisfy(\.done)
        // A stack, not a Group: with the card hidden a Group is nothing, and the tasks that load it would never start.
        VStack(spacing: 0) {
            if loaded, (seen ?? kept).isEmpty {
                card(items)
            }
        }
        .onAppear { if seen == nil { seen = kept } }
        .onChange(of: complete, initial: true) { _, done in if done, kept.isEmpty { kept = "done" } }
        // The App is set on the server and the broker restarts to take it: ask again when the connection comes back.
        .task(id: client.connection == .open) { await loadApp() }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .sheet(isPresented: $addMachine) { AddMachineSheet() }
    }

    private func card(_ items: [StartItem]) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text("Getting Started \u{00B7} \(items.filter(\.done).count) of \(items.count)")
                    .font(Theme.F.footnote)
                    .foregroundStyle(Theme.text2)
                Spacer()
                Button {
                    kept = "dismissed"
                    seen = "dismissed"
                } label: {
                    Image(systemName: "xmark").font(.scaled(size: 13, weight: .semibold)).foregroundStyle(Theme.text3)
                        .frame(width: 30, height: 30)
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Dismiss")
                .accessibilityIdentifier("gs-dismiss")
            }
            .padding(.horizontal, 4)
            Group2 {
                ForEach(Array(items.enumerated()), id: \.element.id) { i, it in
                    if i > 0 { Sep() }
                    row(it)
                }
            }
            if command, !(items.first { $0.key == .github }?.done ?? true) {
                Text("Whoever runs the broker adds the App on its server:")
                    .font(Theme.F.footnote).foregroundStyle(Theme.text2).padding(.horizontal, 4)
                HStack(spacing: 10) {
                    Text(verbatim: Self.configure).font(Theme.F.monoBody).foregroundStyle(Theme.text2).lineLimit(2)
                    Spacer(minLength: 4)
                    Button("Copy") {
                        Clipboard.copy(Self.configure)
                        model.show("Copied")
                    }
                    .buttonStyle(.pillPrimary)
                    .accessibilityIdentifier("copy")
                }
                .padding(12)
                .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.overlay(0.07)))
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("github-app-command")
            }
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.vertical, 8)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("getting-started")
    }

    private func row(_ it: StartItem) -> some View {
        let line = HStack(spacing: 10) {
            ZStack {
                if it.done {
                    Image(systemName: "checkmark").font(.scaled(size: 12, weight: .bold)).foregroundStyle(Theme.text).accessibilityHidden(true)
                } else {
                    Circle().strokeBorder(Theme.text3, lineWidth: 1.5)
                }
            }
            .frame(width: 18, height: 18)
            Text(it.label).font(Theme.F.body).foregroundStyle(it.waits ? Theme.text3 : Theme.text)
            Spacer(minLength: 4)
            if !it.done {
                Image(systemName: "chevron.right").font(.scaled(size: Theme.mac ? 11 : 14, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
            }
        }
        .padding(.horizontal, Theme.S.cell)
        .frame(minHeight: Theme.mac ? 32 : 44)
        .contentShape(Rectangle())
        return Group {
            if it.done {
                line.accessibilityValue("Done")
            } else {
                Button {
                    act(it.key)
                } label: {
                    line
                }.buttonStyle(.plain)
            }
        }
        .accessibilityIdentifier("gs-\(it.key.rawValue)")
    }

    private func act(_ key: StartItem.Key) {
        switch key {
        case .claim: break
        case .passkey:
            #if os(macOS)
                openSettings()
            #else
                nav.account = true
            #endif
        case .computer: addMachine = true
        case .github: command.toggle()
        case .project: nav.newProject = true
        }
    }

    private func loadApp() async {
        if let r = try? await client.call(.repositoryList(.init()), { if case .repositories(let x) = $0 { x } else { nil } }) {
            app = r.app
        } else if app == nil {
            app = false
        }
    }
}
