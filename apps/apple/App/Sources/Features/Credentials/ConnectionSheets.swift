import ClientKit
import DesignSystem
import SwiftUI

/// Add Connection, after Connection is picked in Add a Credential: a name, what it is for, the values and where they
/// are used. A refusal shows the broker's words and saves nothing.
struct AddConnection: View {
    @Environment(AppModel.self) private var model
    let back: () -> Void
    let saved: (String) -> Void
    @State private var form = ConnectionForm()
    @State private var busy = false
    @State private var err = ""

    var body: some View {
        Form {
            ConnectionFields(form: $form)
            ConnectionError(err: err)
        }
        .boardForm()
        .region("add-connection")
        .navigationTitle("Add Connection")
        .toolbar {
            ToolbarItem(placement: .cancellationAction) { Button("Back", action: back) }
            ToolbarItem(placement: .confirmationAction) {
                Button("Add") { Task { await add() } }
                    .disabled(busy || !form.ready)
                    .accessibilityIdentifier("sheet-primary")
            }
        }
    }

    private func add() async {
        busy = true
        err = ""
        defer { busy = false }
        let s = form.sent
        let req = connectionSet(s)
        guard let client = model.client else { return }
        do {
            try await client.send(.credentialSet(req))
            model.show("Connection saved")
            saved("connection:\(s.name)")
        } catch {
            err = error.localizedDescription
        }
    }
}

/// Edit Connection: what it is for, the values and where they are used. A value left empty keeps the one stored; a
/// row removed removes its value. Who can use it and the lease stay as they are.
struct EditConnectionSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let c: Credential
    let saved: () -> Void
    @State private var form = ConnectionForm()
    @State private var busy = false
    @State private var err = ""

    var body: some View {
        NavigationStack {
            Form {
                ConnectionFields(form: $form, adding: false)
                ConnectionError(err: err)
            }
            .boardForm()
            .region("edit-connection")
            .navigationTitle(c.name)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Save") { Task { await save() } }
                        .disabled(busy || !form.ready)
                        .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .sheetSize(520, 520)
        .onAppear {
            form = .editing(name: c.name, description: c.description_p, keys: c.keys.map { ($0.key, $0.hint) }, hosts: c.hosts, plain: c.plain)
        }
    }

    private func save() async {
        busy = true
        err = ""
        defer { busy = false }
        let s = form.sent
        var req = connectionSet(s)
        req.provider = c.provider
        req.machines = c.machines
        req.agents = c.agents
        req.leaseS = c.leaseS
        guard let client = model.client else { return }
        do {
            try await client.send(.credentialSet(req))
            model.show("Connection saved")
            saved()
        } catch {
            err = error.localizedDescription
        }
    }
}

/// The broker's words when it refused the connection.
private struct ConnectionError: View {
    let err: String

    var body: some View {
        if !err.isEmpty {
            Sec { Text(err).foregroundStyle(Theme.danger).accessibilityIdentifier("conn-error") }
        }
    }
}

private func connectionSet(_ s: ConnectionForm.Sent) -> Protocol_V1_CredentialSet {
    .with {
        $0.kind = "connection"
        $0.name = s.name
        $0.description_p = s.description
        $0.values = s.values.map { v in
            .with {
                $0.key = v.key
                $0.value = v.value
            }
        }
        $0.hosts = s.hosts
        $0.plain = s.plain
    }
}
