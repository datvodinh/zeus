import AppRules
import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI

/// iPhone: a project's Settings as its own sheet from the chat's title capsule, closed with the xmark on the left.
struct ProjectSettingsSheet: View {
    @Environment(\.dismiss) private var dismiss
    let project: String

    var body: some View {
        NavigationStack {
            ProjectSettings(project: project)
                .navigationTitle("Settings")
                .inlineTitle()
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) {
                        Button {
                            dismiss()
                        } label: {
                            Image(systemName: "xmark")
                        }
                        .accessibilityLabel("Close")
                        .accessibilityIdentifier("settings-close")
                    }
                }
        }
        .sheetStyle()
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(Theme.R.sheet)
    }
}

/// A project's Settings: the project's name, instructions, which threads can see each other, the computer its
/// coordinator runs on and the machines it may use.
struct ProjectSettings: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    @State private var name = ""
    @State private var instructions = ""
    @State private var visibility = "project"
    @State private var look = ""
    @State private var tone = "1"
    @State private var access: [String: MachineAccess] = [:]
    @State private var busy = false
    @State private var error = ""

    var body: some View {
        let p = model.project(project)
        let edited =
            p.map {
                $0.name != name || $0.instructions != instructions || $0.sessionVisibility != visibility
                    || ProjectLook.avatar(id: $0.id, avatar: $0.avatar).look != look || ProjectLook.avatar(id: $0.id, avatar: $0.avatar).tone != tone
            } ?? false
        let machines = changes(p)
        let dirty = edited || !machines.allow.isEmpty || !machines.revoke.isEmpty
        Page(spacing: 22) {
            Group2(head: "Name") {
                TextField("Name", text: $name)
                    .font(Theme.F.body)
                    .padding(.horizontal, Theme.S.cell)
                    .frame(minHeight: Theme.S.cellHeight)
                    .accessibilityIdentifier("project-name")
            }
            Group2(head: "Instructions") {
                TextField("How the coordinator should work here", text: $instructions, axis: .vertical)
                    .font(Theme.F.body)
                    .lineLimit(3...10)
                    .padding(.horizontal, Theme.S.cell)
                    .padding(.vertical, 14)
                    .accessibilityIdentifier("project-instructions")
            }
            Group2 {
                PickCell(
                    label: "Threads See", selection: $visibility,
                    options: [("tree", "Own thread tree"), ("project", "Whole project")])
                if let p, !p.repos.isEmpty {
                    Sep()
                    Cell("Repositories", value: p.repos.joined(separator: ", "))
                }
                Sep()
                NavigationLink {
                    CoordinatorPage(project: project)
                } label: {
                    Cell("Coordinator", chevron: true) {
                        Text(client.fleet().machines.first { $0.id == p?.coordinatorMachine }?.name ?? "")
                    }
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("project-coordinator")
            }
            if let p { ProjectMachines(project: p, edits: $access) }
            Group2(head: "Mascot") {
                MascotPicker(look: $look, tone: $tone)
            }
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 4) }
            Button("Save") { Task { await save() } }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(!dirty || busy || name.trimmingCharacters(in: .whitespaces).isEmpty)
                .accessibilityIdentifier("project-save")
        }
        .region("project-settings")
        .onAppear(perform: fill)
        .onChange(of: p?.name) { _, _ in if !busy { fill() } }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    /// The machines a save always allows and the ones it takes back.
    private func changes(_ p: Project?) -> (allow: [String], revoke: [String]) {
        guard let p else { return ([], []) }
        return MachineAccess.changes(access) { p.access($0) }
    }

    private func fill() {
        guard let p = model.project(project) else { return }
        name = p.name
        instructions = p.instructions
        visibility = p.sessionVisibility.isEmpty ? "project" : p.sessionVisibility
        let a = ProjectLook.avatar(id: p.id, avatar: p.avatar)
        look = a.look
        tone = a.tone
    }

    private func save() async {
        guard let p = model.project(project) else { return }
        busy = true
        error = ""
        defer { busy = false }
        let machines = changes(p)
        let req = Params.projectUpdate(
            .with {
                $0.id = p.id
                $0.name = name.trimmingCharacters(in: .whitespaces)
                $0.instructions = instructions
                $0.repos = p.repos
                $0.sessionVisibility = visibility
                $0.icon = p.icon
                $0.color = p.color
                $0.avatar = "\(look)-\(tone)"
                $0.allowMachines = machines.allow
                $0.revokeMachines = machines.revoke
            })
        do {
            // Always allowing a machine takes Face ID: the broker says so and the save is sent again after it.
            try await ApproveDraft.stepped(req, client: client, model: model)
            await model.loadProjects()
            access = [:]
            model.show("Saved")
        } catch {
            self.error = error.localizedDescription
        }
    }
}
