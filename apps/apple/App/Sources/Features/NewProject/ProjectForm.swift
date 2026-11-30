import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// New Project's form (component 54): the Mochi and its fills, the name, the coordinator's computer, the repositories.
/// On the Mac the name is first and the twelve Mochis are all there.
struct ProjectForm: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Bindable var draft: ProjectDraft
    let create: () -> Void
    var typing: FocusState<Bool>.Binding?
    @State private var addMachine = false

    var body: some View {
        let machines = client.fleet().machines
        VStack(spacing: 0) {
            #if os(macOS)
                NameWell(name: $draft.name, typing: typing, submit: create)
                MochiGrid(look: $draft.look, tone: draft.tone).padding(.top, 24)
                MochiFills(look: draft.look, tone: $draft.tone).padding(.top, 20)
            #else
                MochiRow(look: $draft.look, tone: draft.tone).padding(.horizontal, -Theme.S.edge)
                MochiFills(look: draft.look, tone: $draft.tone).padding(.top, 12)
                NameWell(name: $draft.name, typing: typing, submit: create).padding(.top, 12)
            #endif
            Group2 {
                CoordinatorRow(
                    hosts: CoordinatorRow.eligible(machines).hosts, chosen: draft.host, choose: { draft.chosen = $0 },
                    add: { addMachine = true })
            }
            .padding(.top, Theme.mac ? 22 : 12)
            if !draft.repos.isEmpty {
                Group2(head: "Repositories") {
                    ForEach(Array(draft.repos.enumerated()), id: \.element.repo) { i, r in
                        if i > 0 { Sep() }
                        RepoRow(
                            name: RepoName.short(r.repo, among: draft.repos.map(\.repo)), places: places(r, machines),
                            on: draft.picked.contains(r.repo)
                        ) { draft.toggle(r.repo) }
                    }
                }
                .padding(.top, Theme.mac ? 18 : 22)
                .region("project-repos")
            }
        }
        .opacity(draft.busy ? 0.5 : 1)
        .disabled(draft.busy)
        .region("project-form")
        .sheet(isPresented: $addMachine) { AddMachineSheet() }
        .onAppear { draft.face(model.projects) }
        .onChange(of: machines, initial: true) { _, now in draft.place(now) }
        .onChange(of: draft.picked) { _, _ in draft.place(machines) }
        .onChange(of: draft.chosen) { _, _ in draft.place(machines) }
        .task { await draft.load(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        // A computer that just joined brings its repositories.
        .onChange(of: machines.filter { $0.status == "approved" }.map(\.id)) { _, _ in Task { await draft.load(client) } }
    }

    /// The computers that have it, by name; "offline" after them when none is on.
    private func places(_ r: Protocol_V1_RepoItem, _ machines: [MachineVm]) -> String {
        let have = machines.filter { r.machines.contains($0.id) }
        let off = !have.isEmpty && !have.contains { $0.online }
        return (have.map(\.name) + (off ? ["offline"] : [])).joined(separator: " \u{00B7} ")
    }
}
