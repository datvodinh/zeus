import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct AgentsThere: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let m: MachineVm
    @State private var signing: SheetKey?

    var body: some View {
        let info = client.info(m.id)
        Page {
            Rows {
                ForEach(m.agents, id: \.self) { harness in
                    let found = info?.signIn(harness)
                    let out = found?.state == "no" && SignInSheet.signsIn(harness)
                    AgentRow(harness: harness, line: found?.words ?? "", signIn: out) {
                        if out { signing = SheetKey(id: harness) } else { nav.open(.harness(harness)) }
                    }
                    .accessibilityIdentifier("signin-\(harness)")
                }
                ForEach(m.keptOff(info), id: \.self) { harness in
                    AgentRow(harness: harness, line: "Not allowed here", action: { Task { await model.run(m.allowing(harness)) } }) {
                        ActWords("Allow")
                    }
                    .accessibilityIdentifier("allow-\(harness)")
                }
            }
        }
        .bar(BarName(name: "Agents", plain: true)) { Text(m.name) }
        .sheet(item: $signing) { SignInSheet(harness: $0.id, machine: m.name) }
        .region("machine-signins")
    }
}

struct ProjectsThere: View {
    @Environment(AppModel.self) private var model
    let m: MachineVm

    var body: some View {
        Page {
            Rows {
                ForEach(model.projects, id: \.id) { p in
                    let host = p.coordinatorMachine == m.id
                    AccessCell(label: p.name, sub: host ? "Runs here" : "", access: p.access(m.id), fixed: host, id: "access-\(p.id)") { set(p, $0) }
                }
            }
        }
        .bar(BarName(name: "Projects", plain: true)) { Text(m.name) }
        .region("machine-projects")
    }

    private func set(_ p: Project, _ to: MachineAccess) {
        var update = Protocol_V1_ProjectUpdate(p)
        if to == .always { update.allowMachines = [m.id] } else { update.revokeMachines = [m.id] }
        let params = Params.projectUpdate(update)
        Task { if await model.steps(params) { await model.loadProjects() } }
    }
}
