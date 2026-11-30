import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// New Project's form (component 54): the Mochi and its fills, the name, the coordinator's computer, the repositories.
/// On the Mac the name is first and the twelve Mochis are all there. Only the repositories scroll. When the keyboard
/// leaves no room for the whole Coordinator row it goes, and where Text is too large for anything else the form scrolls.
struct ProjectForm: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Bindable var draft: ProjectDraft
    let create: () -> Void
    let typing: FocusState<Bool>.Binding
    var top: CGFloat = 12
    @State private var addMachine = false
    @State private var room = CGFloat.zero
    @State private var face = CGFloat.zero
    @State private var row = CGFloat.zero

    private static let least: CGFloat = 120

    /// Nothing but scrolling shows the rest.
    private var tall: Bool {
        if room == 0 { return false }
        if typing.wrappedValue { return face > room }
        return face + row + (draft.repos.isEmpty ? 0 : Self.least) > room
    }

    var body: some View {
        let machines = client.fleet().machines
        ScrollView {
            VStack(spacing: 0) {
                VStack(spacing: 0) { who }
                    .padding(.top, top)
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.height
                    } action: {
                        face = $0
                    }
                Group2 {
                    CoordinatorRow(
                        hosts: CoordinatorRow.eligible(machines).hosts, chosen: draft.host, choose: { draft.chosen = $0 },
                        add: { addMachine = true })
                }
                .padding(.top, Theme.mac ? 22 : 12)
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    row = $0
                }
                .opacity(tall || room == 0 || face + row <= room ? 1 : 0)
                if !draft.repos.isEmpty {
                    if tall {
                        repos(machines)
                    } else {
                        ScrollView { repos(machines).padding(.bottom, FadeUnder.edge) }
                            .scrollBounceBehavior(.basedOnSize)
                            .modifier(FadeUnder(top: Self.gap))
                            .frame(height: max(0, room - face - row))
                    }
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, tall ? FadeUnder.edge : 0)
        }
        .scrollDisabled(!tall)
        .scrollBounceBehavior(.basedOnSize)
        .modifier(FadeUnder(bottom: tall ? FadeUnder.edge : 0))
        .frame(maxHeight: .infinity)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.height
        } action: {
            room = $0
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

    private static let gap: CGFloat = Theme.mac ? 18 : 22

    @ViewBuilder private var who: some View {
        #if os(macOS)
            NameWell(name: $draft.name, typing: typing, submit: create)
            MochiGrid(look: $draft.look, tone: draft.tone).padding(.top, 24)
            MochiFills(look: draft.look, tone: $draft.tone).padding(.top, 20)
        #else
            MochiRow(look: $draft.look, tone: draft.tone).padding(.horizontal, -Theme.S.edge)
            MochiFills(look: draft.look, tone: $draft.tone).padding(.top, 12)
            NameWell(name: $draft.name, typing: typing, submit: create).padding(.top, 12)
        #endif
    }

    private func repos(_ machines: [MachineVm]) -> some View {
        Group2(head: "Repositories") {
            ForEach(Array(draft.repos.enumerated()), id: \.element.repo) { i, r in
                if i > 0 { Sep() }
                RepoRow(
                    name: RepoName.short(r.repo, among: draft.repos.map(\.repo)), places: places(r, machines),
                    on: draft.picked.contains(r.repo)
                ) { draft.toggle(r.repo) }
            }
        }
        .padding(.top, Self.gap)
        .region("project-repos")
    }

    /// The computers that have it, by name; "offline" after them when none is on.
    private func places(_ r: Protocol_V1_RepoItem, _ machines: [MachineVm]) -> String {
        let have = machines.filter { r.machines.contains($0.id) }
        let off = !have.isEmpty && !have.contains { $0.online }
        return (have.map(\.name) + (off ? ["offline"] : [])).joined(separator: " \u{00B7} ")
    }
}
