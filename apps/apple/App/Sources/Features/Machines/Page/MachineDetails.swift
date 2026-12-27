import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct About: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let m: MachineVm
    @State private var saves = InOrder()

    var body: some View {
        Rows {
            SavedRow(label: "Name", value: m.name, needed: true, most: 64, id: "machine-name") { name in put { $0.name = name } }
        }
        SavedWords(label: "What it does for you", value: client.info(m.id)?.description_p ?? "", id: "machine-description") { words in
            put { $0.description_p = String(words.prefix(500)) }
        }
    }

    private func put(_ set: (inout Protocol_V1_MachineDecide) -> Void) {
        var next = Protocol_V1_MachineDecide()
        next.machine = m.id
        next.decision = "update"
        set(&next)
        let params = Params.machineDecide(next)
        Task {
            _ = await saves.run {
                guard await model.run(params) != nil else { return false }
                _ = try? await client.loadWorkers()
                return true
            }
        }
    }
}

struct OutsideSandbox: View {
    @Environment(AppModel.self) private var model
    let m: MachineVm
    @State private var asking = false

    var body: some View {
        Rows {
            ToggleCell("Run scripts without a sandbox", isOn: scripts, id: "host-scripts")
        }
        .sheet(isPresented: $asking) {
            PasskeySheet(title: m.name, question: "Let scripts run without a sandbox?", id: "outside", change: change(true))
        }
    }

    private var scripts: Binding<Bool> {
        Binding {
            m.hostScripts
        } set: { on in
            if on { asking = true } else { Task { await model.run(change(false)) } }
        }
    }

    private func change(_ on: Bool) -> Params {
        .machineDecide(
            .with {
                $0.machine = m.id
                $0.decision = "update"
                $0.hostScripts = on
            })
    }
}
