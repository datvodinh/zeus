import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// What you set for a worker here, in place of its daemon's flags. The rows show what the worker says holds.
struct WorkerSettings: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let machine: String

    var body: some View {
        if let m = client.workers.first(where: { $0.id == machine }) {
            if m.hasSettings {
                rows(m)
                Checkouts(machine: m, set: set)
            } else {
                Group2(head: "Settings") {
                    Cell("After its next update", value: m.version.isEmpty ? "Unknown" : m.version, mono: true)
                }
                .region("machine-settings")
            }
        }
    }

    private func rows(_ m: Protocol_V1_Machine) -> some View {
        Group2(head: "Settings") {
            EditorRow(machine: m, set: set)
            Sep()
            // A daemon that takes other settings and is too old for this one says nothing of it.
            if m.settings.applied.hasDesktops {
                desktops(m)
                Sep()
            }
            idle(m)
            if m.settings.locked {
                Sep()
                Cell("Locked on this computer").accessibilityIdentifier("setting-locked")
            }
        }
        .region("machine-settings")
    }

    @ViewBuilder
    private func desktops(_ m: Protocol_V1_Machine) -> some View {
        let s = m.settings
        let chosen = s.chosen.hasDesktops ? s.chosen.desktops : nil
        let row = m.standing(.desktops, chosen: chosen, applied: s.applied.desktops)
        if row != .local, row != .locked, !s.desktopsFound, chosen != true {
            Cell("Agent Desktops", value: "Not installed").accessibilityIdentifier("setting-desktops")
        } else {
            let on = Binding(
                get: { chosen ?? s.applied.desktops }, set: { on in Task { await set(.with { $0.desktops = on }) } })
            SettingCell(label: "Agent Desktops", standing: row, value: s.applied.desktops ? "On" : "Off", id: "setting-desktops") {
                BoardSwitch(isOn: on)
                    .accessibilityRepresentation { Toggle("Agent Desktops", isOn: on) }
                    .accessibilityIdentifier("setting-desktops-switch")
            }
        }
    }

    private func idle(_ m: Protocol_V1_Machine) -> some View {
        let s = m.settings
        let applied = s.applied.hasIdleMinutes ? s.applied.idleMinutes : 10
        let chosen = s.chosen.hasIdleMinutes ? s.chosen.idleMinutes : nil
        return SettingCell(
            label: "Close Idle Sessions", standing: m.standing(.idle, chosen: chosen, applied: applied),
            value: WorkerSetting.idleName(applied), id: "setting-idle"
        ) {
            SettingPicker(
                label: "Close Idle Sessions", now: chosen ?? applied,
                options: WorkerSetting.idleTimes.map { ($0, WorkerSetting.idleName($0)) }, id: "setting-idle-pick"
            ) { minutes in Task { await set(.with { $0.idleMinutes = minutes }) } }
        }
    }

    /// Sends a change, with your passkey where the broker asks for it, and reads the worker again.
    private func set(_ s: Protocol_V1_MachineSettings) async {
        let sent = await RealScreen.stepped(
            .machineDecide(
                .with {
                    $0.machine = machine
                    $0.decision = "update"
                    $0.settings = s
                }), model: model)
        if sent != nil { _ = try? await client.loadWorkers() }
    }
}

/// A setting's menu, its value on the right as in the other pickers.
struct SettingPicker<V: Hashable>: View {
    let label: String
    let now: V
    let options: [(V, String)]
    let id: String
    let change: (V) -> Void

    var body: some View {
        Picker(label, selection: Binding(get: { now }, set: { if $0 != now { change($0) } })) {
            ForEach(options, id: \.0) { o in Text(o.1).tag(o.0) }
        }
        .labelsHidden()
        .pickerStyle(.menu)
        .tint(Theme.text2)
        .fixedSize()
        .accessibilityIdentifier(id)
    }
}

extension Protocol_V1_Machine {
    func standing<V: Equatable>(_ setting: WorkerSetting, chosen: V?, applied: V) -> WorkerSetting.Standing {
        setting.standing(
            chosen: chosen, applied: applied,
            on: .init(online: online, locked: settings.locked, local: settings.local, errors: settings.errors))
    }
}
