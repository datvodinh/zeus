import ClientKit
import DesignSystem
import SwiftUI

struct ConnectionDetailScreen: View {
    @Environment(Client.self) private var client
    let key: String
    @State private var creds: [Credential]?

    var body: some View {
        Group {
            if let c = creds?.first(where: { $0.key == key }) {
                ConnectionPage(c: c) { await reload() }
            } else if creds != nil {
                EmptyState(title: "")
            } else {
                Dots()
            }
        }
        .navigationTitle(creds?.first(where: { $0.key == key })?.name ?? "")
        .task { await reload() }
    }

    private func reload() async { creds = await loadCredentials(client) }
}

/// A connection's page (connectors P8): what it is for, its values, where it is used, where it is allowed and the
/// computers that may use it, then Edit, Revoke Everywhere and Delete. Each Revoke and Delete asks once.
struct ConnectionPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let c: Credential
    let changed: () async -> Void
    @State private var edit = false
    @State private var scope = false
    @State private var revoking: Protocol_V1_ConnectionUse?
    @State private var revokeAll = false
    @State private var deleting = false

    var body: some View {
        let threads = c.threads.count
        Form {
            Sec {
                Text(c.name).font(.scaled(size: Theme.mac ? 15 : 20, weight: .semibold, design: .monospaced))
            }
            ConnectionSections(c: c)
            AllowedIn(c: c) { revoking = $0 }
            Sec("Computers") {
                Button {
                    scope = true
                } label: {
                    LabeledContent("May Be Used On", value: c.machines.isEmpty ? "All" : c.machines.joined(separator: ", "))
                }
                .accessibilityIdentifier("scope-machines")
            }
            .foregroundStyle(Theme.text)
            Sec {
                Button("Edit Connection") { edit = true }
                    .foregroundStyle(Theme.text)
                    .accessibilityIdentifier("conn-edit")
                if threads > 0 {
                    Button("Revoke Everywhere", role: .destructive) { revokeAll = true }
                        .accessibilityIdentifier("revoke-all")
                }
                Button("Delete Connection", role: .destructive) { deleting = true }
                    .accessibilityIdentifier("conn-delete")
            }
        }
        .boardForm()
        .region("credential-detail")
        .sheet(isPresented: $edit) {
            EditConnectionSheet(c: c) {
                edit = false
                Task { await changed() }
            }
        }
        .sheet(isPresented: $scope) {
            ScopeSheet(title: c.name, scope: Scope(machines: c.machines)) { s in
                scope = false
                Task { await save(machines: s.machines) }
            }
        }
        .confirmationDialog(
            ConnectionWords.revokeTitle(name: c.name, thread: revoking?.title ?? ""),
            isPresented: Binding(get: { revoking != nil }, set: { if !$0 { revoking = nil } }),
            titleVisibility: .visible, presenting: revoking
        ) { u in
            Button("Revoke", role: .destructive) { Task { await disallow(thread: u.thread) } }
                .accessibilityIdentifier("revoke-confirm")
        } message: { _ in
            Text(ConnectionWords.revokeMessage(name: c.name))
        }
        .confirmationDialog(ConnectionWords.revokeAllTitle(name: c.name), isPresented: $revokeAll, titleVisibility: .visible) {
            Button("Revoke Everywhere", role: .destructive) { Task { await disallow(thread: "") } }
                .accessibilityIdentifier("revoke-all-confirm")
        } message: {
            Text(ConnectionWords.revokeAllMessage(threads: threads))
        }
        .confirmationDialog(ConnectionWords.deleteTitle(name: c.name), isPresented: $deleting, titleVisibility: .visible) {
            Button("Delete Connection", role: .destructive) { Task { await delete() } }
                .accessibilityIdentifier("delete-confirm")
        } message: {
            Text(ConnectionWords.deleteMessage(threads: threads, schedules: c.schedules.count))
        }
    }

    /// An empty thread takes it away from every thread; schedules keep it.
    private func disallow(thread: String) async {
        let req = Protocol_V1_CredentialDisallow.with {
            $0.name = c.name
            $0.thread = thread
        }
        if await model.run(.credentialDisallow(req)) != nil {
            model.show("Connection revoked")
            await changed()
        }
    }

    private func delete() async {
        let req = Protocol_V1_CredentialRevoke.with {
            $0.kind = c.kind
            $0.name = c.name
            $0.delete = true
        }
        if await model.run(.credentialRevoke(req)) != nil {
            model.show("Connection deleted")
            nav.back()
            await changed()
        }
    }

    private func save(machines: [String]) async {
        let req = Protocol_V1_CredentialSet.with {
            $0.kind = c.kind
            $0.name = c.name
            $0.provider = c.provider
            $0.machines = machines
            // A connection is saved with its description and hosts, or it would lose them; no values keeps them all.
            $0.description_p = c.description_p
            $0.hosts = c.hosts
        }
        if await model.run(.credentialSet(req)) != nil { await changed() }
    }
}
