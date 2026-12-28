import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct NodePage: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let m: MachineVm
    @State private var calls: [Protocol_V1_CapabilityCallInfo] = []
    @State private var removing = false

    var body: some View {
        Page {
            Rows("Commands", leads: true) {
                ForEach(m.commands, id: \.name) { command in
                    Cell(command.signature, value: command.write ? "Can change things" : "Only reads", mono: true).accessibilityIdentifier("node-command")
                }
            }
            if !calls.isEmpty { Rows("Last used by") { ForEach(calls, id: \.id, content: row) } }
            Rows { Cell("Projects", value: "All") }
        }
        .bar(BarName(name: m.name)) {
            Text(m.line())
        } buttons: {
            MoreMenu(id: "machine-more") {
                Button("Remove\u{2026}", role: .destructive) { removing = true }.accessibilityIdentifier("remove")
            }
        }
        .modifier(Removal(m: m, asking: $removing))
        .task(id: m.id) {
            while !Task.isCancelled {
                await load()
                try? await Task.sleep(for: .seconds(15))
            }
        }
        .region("node-detail")
    }

    private func row(_ call: Protocol_V1_CapabilityCallInfo) -> some View {
        Cell(
            call.threadTitle, sub: Fmt.mark(call.atMs), value: outcome(call), action: call.thread.isEmpty ? nil : { nav.open(.thread(call.thread)) }
        )
        .monospacedDigit()
        .accessibilityIdentifier("node-call")
    }

    private func outcome(_ call: Protocol_V1_CapabilityCallInfo) -> String {
        switch call.status {
        case "ok": Fmt.count(Int(call.rows), "row")
        case "denied": "Not allowed"
        case "running": "Working"
        default: "Failed"
        }
    }

    private func load() async {
        let got = try? await client.call(.nodeCalls(.with { $0.machine = m.id })) { if case .nodeCalls(let x) = $0 { x.calls } else { nil } }
        if let got { calls = got }
    }
}
