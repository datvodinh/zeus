import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct AgentsHere: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let m: MachineVm
    @State private var signing: SheetKey?

    var body: some View {
        let info = client.info(m.id)
        let (used, others) = m.agents(info, Stores.agents.now ?? [])
        Rows {
            ForEach(used, id: \.self) { harness in
                let found = info?.signIn(harness)
                let out = found?.state == "no" && SignInSheet.signsIn(harness)
                AgentRow(harness: harness, line: found?.words ?? "", signIn: out) {
                    if out { signing = SheetKey(id: harness) } else { nav.open(.harness(harness)) }
                }
                .accessibilityIdentifier("signin-\(harness)")
            }
            if !others.isEmpty {
                Menu {
                    ForEach(others, id: \.self) { harness in
                        Button(Fmt.harness(harness)) { Task { await model.use(harness, on: m) } }.accessibilityIdentifier("allow-\(harness)")
                    }
                } label: {
                    Cell("Add an Agent")
                }
                .menuStyle(.button)
                .buttonStyle(.row)
                .menuIndicator(.hidden)
                .accessibilityIdentifier("add-agent")
            }
        }
        .sheet(item: $signing) { SignInSheet(harness: $0.id, machine: m.id) }
        .keeps(Stores.agents)
        .region("machine-agents")
    }
}
