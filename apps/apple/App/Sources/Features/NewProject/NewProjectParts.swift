import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct NewProjectName: View {
    @Bindable var draft: ProjectDraft
    let create: () -> Void
    @FocusState private var typing: Bool

    var body: some View {
        let field = TextField("Name", text: $draft.name, prompt: Text("Name").foregroundStyle(Theme.text3))
            .textFieldStyle(.plain)
            .autocorrectionDisabled()
            #if os(iOS)
                .textInputAutocapitalization(.sentences)
            #endif
            .submitLabel(.done)
            .focused($typing)
            .onSubmit(create)
            .accessibilityLabel("Name")
            .accessibilityIdentifier("project-name")
        Group {
            if Kit.wide {
                field.field()
            } else {
                field.font(.role(.title)).foregroundStyle(Theme.text).tint(Theme.accent).multilineTextAlignment(.center)
            }
        }
        .modifier(FocusOnArrival(typing: $typing))
    }
}

private struct FocusOnArrival: ViewModifier {
    let typing: FocusState<Bool>.Binding
    @State private var here = false

    func body(content: Content) -> some View {
        content
            .modifier(Arrived(here: $here))
            .onChange(of: here) { _, now in if now { typing.wrappedValue = true } }
    }
}

struct NewProjectRows: View {
    @Environment(Client.self) private var client
    @Bindable var draft: ProjectDraft
    let code: () -> Void
    let add: () -> Void

    var body: some View {
        let machines = client.fleet().machines
        let hosts = ProjectDraft.hosts(machines)
        let host = draft.host(machines)
        if !draft.wrong.isEmpty {
            Text(draft.wrong)
                .words(.sub)
                .foregroundStyle(Theme.danger)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, Kit.now.rowSide)
                .accessibilityIdentifier("create-failed")
        }
        Rows {
            Cell("Code", value: draft.code, chevron: true, action: code).accessibilityIdentifier("project-code")
            if hosts.isEmpty {
                Cell(
                    "Runs on", sub: machines.contains { $0.status == "approved" } ? "None of your machines can run a project" : "",
                    value: "Add a Machine", action: add
                )
                .accessibilityIdentifier("coordinator-add")
            } else if hosts.count == 1 {
                Cell("Runs on", value: hosts[0].name)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("coordinator-row")
            } else {
                PickCell(
                    "Runs on", selection: Binding(get: { host?.id ?? "" }, set: { draft.chosen = $0 }),
                    options: hosts.map { ($0.id, $0.online ? $0.name : "\($0.name), offline") }, id: "project-coordinator",
                    off: Set(hosts.filter { !$0.online && $0.id != host?.id }.map(\.id)))
            }
        }
    }
}

struct NewProjectTasks: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let draft: ProjectDraft

    func body(content: Content) -> some View {
        content
            .onAppear { draft.dress(model.projects) }
            .task(id: "fleet") { await client.watching([Streams.fleet]) }
            .task(id: client.fleet().machines.count { $0.status == "approved" }) { await draft.reach.load(client) }
    }
}
