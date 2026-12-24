import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct WorkerSettings: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let machine: Protocol_V1_Machine

    var body: some View {
        if machine.hasSettings {
            Rows("Settings") {
                EditorRow(machine: machine, set: set)
                if machine.settings.applied.hasDesktops { desktops }
                idle
                if machine.settings.locked { Cell("Locked on the machine itself").accessibilityIdentifier("setting-locked") }
            }
            .region("machine-settings")
            Checkouts(machine: machine, set: set)
        } else {
            Rows("Settings") { Cell("After its next update", value: machine.version.isEmpty ? "Unknown" : machine.version).monospacedDigit() }
                .region("machine-settings")
        }
    }

    @ViewBuilder private var desktops: some View {
        let s = machine.settings
        let chosen = s.chosen.hasDesktops ? s.chosen.desktops : nil
        let row = machine.standing(.desktops, chosen: chosen, applied: s.applied.desktops)
        let label = "Agent desktops"
        if !row.isYours {
            Cell(label, sub: row.words, value: s.applied.desktops ? "On" : "Off").accessibilityIdentifier("setting-desktops")
        } else if s.desktopsFound || chosen == true {
            ToggleCell(label, sub: row.words, wrong: row.refusal, isOn: on(chosen ?? s.applied.desktops), id: "setting-desktops")
        } else {
            Cell(label, value: "Not installed").accessibilityIdentifier("setting-desktops")
        }
    }

    private func on(_ now: Bool) -> Binding<Bool> {
        Binding {
            now
        } set: { on in
            set(.with { $0.desktops = on })
        }
    }

    private var idle: some View {
        let s = machine.settings
        let applied = s.applied.hasIdleMinutes ? s.applied.idleMinutes : 10
        let chosen = s.chosen.hasIdleMinutes ? s.chosen.idleMinutes : nil
        return SettingPick(
            label: "Close idle sessions", row: machine.standing(.idle, chosen: chosen, applied: applied), value: WorkerSetting.idleName(applied),
            now: chosen ?? applied, options: WorkerSetting.idleTimes.map { ($0, WorkerSetting.idleName($0)) }, id: "setting-idle"
        ) { minutes in
            set(.with { $0.idleMinutes = minutes })
        }
    }

    private func set(_ settings: Protocol_V1_MachineSettings) {
        let params = machine.changing(settings)
        Task { if await model.steps(params) { _ = try? await client.loadWorkers() } }
    }
}

struct SettingPick<V: Hashable>: View {
    let label: String
    let row: WorkerSetting.Standing
    let value: String
    let now: V
    let options: [(V, String)]
    let id: String
    var off: Set<V> = []
    let change: (V) -> Void

    var body: some View {
        if row.isYours {
            PickCell(
                label, sub: row.words, wrong: row.refusal,
                selection: Binding {
                    now
                } set: {
                    if $0 != now { change($0) }
                }, options: options,
                id: "\(id)-pick", off: off, going: row == .applying)
        } else {
            Cell(label, sub: row.words, value: value).accessibilityIdentifier(id)
        }
    }
}

extension Protocol_V1_Machine {
    func changing(_ settings: Protocol_V1_MachineSettings) -> Params {
        .machineDecide(
            .with {
                $0.machine = id
                $0.decision = "update"
                $0.settings = settings
            })
    }

    func standing<V: Equatable>(_ setting: WorkerSetting, chosen: V?, applied: V) -> WorkerSetting.Standing {
        setting.standing(
            chosen: chosen, applied: applied,
            on: .init(online: online, locked: settings.locked, local: settings.local, errors: settings.errors))
    }
}
