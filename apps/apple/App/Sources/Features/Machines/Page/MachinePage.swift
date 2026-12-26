import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct MachinePage: View {
    enum Part { case main, agents, projects, details }

    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    var part = Part.main

    var body: some View {
        let fleet = client.fleet()
        let m = fleet.machines.first { $0.id == id && $0.status != "revoked" }
        ZStack {
            if let m {
                page(m)
            } else if fleet.loaded {
                Gone(what: .machine).bar(BarName(name: "Machine", plain: true))
            } else {
                Loading(ready: false) {
                    EmptyView()
                } skeleton: {
                    RowBones(groups: [3, 3])
                }.screen().bar(BarName(name: "Machine", plain: true))
            }
        }
        .modifier(WatchesMachines())
        .task(id: id) {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(15))
                if !Task.isCancelled { _ = try? await client.loadWorkers() }
            }
        }
        .onChange(of: m?.status) { was, now in if was == "pending", now == nil { nav.leave(.machine(id)) } }
        #if DEBUG
            .task(id: id) { if part == .main, TestLaunch.machineDetails(ProcessInfo.processInfo.environment) { nav.open(.machineDetails(id)) } }
        #endif
    }

    @ViewBuilder private func page(_ m: MachineVm) -> some View {
        if m.status == "pending" {
            WaitingPage(m: m)
        } else {
            switch part {
            case .agents: AgentsThere(m: m)
            case .projects: ProjectsThere(m: m)
            case .details: MachineDetails(m: m)
            case .main: if m.role == "capability" { NodePage(m: m) } else { MainPage(m: m) }
            }
        }
    }
}

struct Removal: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let m: MachineVm
    @Binding var asking: Bool

    func body(content: Content) -> some View {
        content.sheet(isPresented: $asking) {
            ConfirmSheet(ask: "Remove \(m.name)?", act: "Remove", id: "remove-sheet", actId: "remove-confirm") {
                Task {
                    if !Kit.wide { try? await Task.sleep(for: .milliseconds(300)) }
                    nav.leave(.machine(m.id))
                }
                remove()
            }
        }
    }

    private func remove() {
        let params = Params.machineDecide(
            .with {
                $0.machine = m.id
                $0.decision = "revoke"
            })
        Later.shared.hold(m.id, "Removed", model: model) {
            _ = try await model.client?.send(params)
            Snapshots.forget(m.id)
        }
    }
}
