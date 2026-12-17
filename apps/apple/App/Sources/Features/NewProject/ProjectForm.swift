import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// New Project's form (component 54): the Mochi, its fills and the name (first on the Mac), the coordinator's computer,
/// the repository. Only the repositories scroll, until the keyboard or a large Text size leaves them no room
/// (`FormLaying`): then the whole form does. A touch anywhere but the name, or a scroll, puts the keyboard away.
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
    @State private var position = ScrollPosition(edge: .top)

    /// Nothing but scrolling shows the rest.
    private var tall: Bool { FormLaying.scrolls(room: room, face: face, row: row, list: draft.reach != nil) }
    private var away: TouchClosesKeyboard { TouchClosesKeyboard(alone: false) }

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
                        add: { addMachine = true }, computers: machines.filter { $0.status == "approved" }.count)
                }
                .padding(.top, Theme.mac ? 22 : 12)
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    row = $0
                }
                .modifier(away)
                if draft.reach != nil {
                    if tall {
                        repos(machines).modifier(away)
                    } else {
                        ScrollView { repos(machines).modifier(away).padding(.bottom, FadeUnder.edge) }
                            .scrollBounceBehavior(.basedOnSize)
                            .scrollDismissesKeyboard(.immediately)
                            .modifier(FadeUnder(top: Self.gap))
                            .frame(height: FormLaying.list(room: room, face: face, row: row))
                    }
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, tall ? FadeUnder.edge : 0)
            .background { Color.clear.contentShape(Rectangle()).modifier(away) }
        }
        .scrollDisabled(!tall)
        .scrollBounceBehavior(.basedOnSize)
        .scrollDismissesKeyboard(.immediately)
        .scrollPosition($position)
        // The keyboard going gives the room back mid-scroll: the form that fits again starts from its top.
        .onChange(of: tall) { _, now in if !now { position.scrollTo(edge: .top) } }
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
            MochiRow(look: $draft.look, tone: draft.tone).padding(.horizontal, -Theme.S.edge).modifier(away)
            MochiFills(look: draft.look, tone: $draft.tone).padding(.top, 12).modifier(away)
            NameWell(name: $draft.name, typing: typing, submit: create).padding(.top, 12)
        #endif
    }

    @ViewBuilder private func repos(_ machines: [MachineVm]) -> some View {
        if let reach = draft.reach, reach.app {
            VStack(alignment: .leading, spacing: 8) {
                Group2(head: "Repository") {
                    ForEach(Array(reach.repositories.enumerated()), id: \.element.name) { i, r in
                        if i > 0 { Sep() }
                        RepoRow(
                            name: RepoName.short(r.name, among: reach.repositories.map(\.name)),
                            places: r.takenBy.isEmpty ? places(r, machines) : "Used by another project",
                            on: !draft.make && draft.picked == r.name, off: !r.takenBy.isEmpty
                        ) { draft.choose(r.name) }
                    }
                    if !reach.owners.isEmpty {
                        if !reach.repositories.isEmpty { Sep() }
                        RepoRow(
                            name: "Make a new private repository",
                            places: draft.make && !draft.repository.isEmpty
                                ? "\(draft.repository), made by the GitHub App" : "Named from the project\u{2019}s name",
                            on: draft.make, id: "make-repository"
                        ) { draft.makeNew() }
                    }
                }
                Text("The list is every repository the GitHub App can reach. To add one, give the App access to it on GitHub.")
                    .font(.scaled(size: 14)).foregroundStyle(Theme.text2).padding(.horizontal, Theme.S.cell)
            }
            .padding(.top, Self.gap)
            .region("project-repos")
        } else {
            Group2(head: "Repository") {
                VStack(alignment: .leading, spacing: 2) {
                    Text("This broker has no GitHub App.").font(.scaled(size: 19)).foregroundStyle(Theme.text)
                    let command = Text(verbatim: GettingStarted.configure).font(Theme.F.monoBody)
                    Text(
                        """
                        A project keeps its work and its state in a GitHub repository. \
                        Whoever runs the broker adds the App on its server with \(command).
                        """
                    )
                    .font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, Theme.S.cell)
                .padding(.vertical, 10)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("no-github-app")
            }
            .padding(.top, Self.gap)
        }
    }

    /// Private or Public, then the computers that have it checked out, by name; "offline" after them when none is on.
    private func places(_ r: Protocol_V1_Repository, _ machines: [MachineVm]) -> String {
        let ids = draft.repos.first { $0.repo == r.name }?.machines ?? []
        let have = machines.filter { ids.contains($0.id) }
        let off = !have.isEmpty && !have.contains { $0.online }
        return ([r.private ? "Private" : "Public"] + have.map(\.name) + (off ? ["offline"] : [])).joined(separator: " \u{00B7} ")
    }
}
