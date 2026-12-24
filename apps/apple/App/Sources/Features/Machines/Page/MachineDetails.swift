import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct MachineDetails: View {
    private typealias Change = Protocol_V1_MachineDecide

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let m: MachineVm
    @State private var saves = InOrder()
    @State private var letsScripts = false

    var body: some View {
        let info = client.info(m.id)
        let hosted = model.projects.filter { m.hostedProjects.contains($0.id) }
        Page {
            Rows {
                SavedRow(label: "Name", value: m.name, needed: true, most: 64, id: "machine-name") { name in put { $0.name = name } }
            }
            SavedWords(label: "What it does for you", value: info?.description_p ?? "", id: "machine-description") { words in
                put { $0.description_p = String(words.prefix(500)) }
            }
            Labels(saved: info?.labels ?? []) { labels in await save { $0.labels = .with { $0.labels = labels } } }
            Rows { ForEach(facts(info), id: \.label) { Cell($0.label, value: $0.value).monospacedDigit() } }.region("machine-system")
            if let info, info.role != "capability" { WorkerSettings(machine: info) }
            Rows("Scripts") {
                Cell("Sandbox", value: m.sandbox ? "Available" : "Not on this machine").accessibilityIdentifier("machine-sandbox")
                ToggleCell("Run outside the sandbox", isOn: scripts, id: "host-scripts")
            }
            .sheet(isPresented: $letsScripts) {
                PasskeySheet(title: m.name, question: "Let scripts run outside the sandbox?", id: "outside", change: .machineDecide(change { $0.hostScripts = true }))
            }
            if !hosted.isEmpty {
                Rows("Runs these projects") {
                    ForEach(hosted, id: \.id) { p in Cell(p.name, chevron: true) { nav.open(.runsOn(p.id)) } }
                }
                .region("machine-hosts")
            }
            KeysInUse(machine: m.name)
        }
        .scrollDismissesKeyboard(.interactively)
        .bar(BarName(name: "Details", plain: true)) { Text(m.name) }
        .region("machine-about")
    }

    private func facts(_ info: Protocol_V1_Machine?) -> [HardwareRow] {
        let hardware = info.flatMap { $0.hasHardware ? $0.hardware : nil }
        let cores = hardware?.cores ?? 0
        return [
            HardwareRow("Graphics", hardware?.gpu ?? ""), HardwareRow("Cores", cores > 0 ? "\(cores)" : ""),
            HardwareRow("Last seen", m.online ? "Now" : m.lastSeenMs > 0 ? Fmt.age(m.lastSeenMs) : "Never"), HardwareRow("Version", m.version),
            HardwareRow("Code", m.fingerprint)
        ].filter { !$0.value.isEmpty }
    }

    private var scripts: Binding<Bool> {
        Binding {
            m.hostScripts
        } set: { on in
            if on { letsScripts = true } else { put { $0.hostScripts = false } }
        }
    }

    private func change(_ set: (inout Change) -> Void) -> Change {
        var next = Change()
        next.machine = m.id
        next.decision = "update"
        set(&next)
        return next
    }

    private func put(_ set: @escaping (inout Change) -> Void) { Task { _ = await save(set) } }

    private func save(_ set: @escaping (inout Change) -> Void) async -> Bool {
        let params = Params.machineDecide(change(set))
        return await saves.run {
            guard await model.run(params) != nil else { return false }
            _ = try? await client.loadWorkers()
            return true
        }
    }
}

private struct Labels: View {
    @Environment(AppModel.self) private var model
    let saved: [String]
    let save: ([String]) async -> Bool
    @State private var labels: [String] = []

    var body: some View {
        Rows("Labels", note: "Notes for you and your projects. They don\u{2019}t change where work runs.") {
            WordRows(words: labels, prompt: "key=value", ids: (word: "machine-label", add: "machine-label-add")) { word in
                guard word.firstMatch(of: #/^[^=\s][^=]*=/#) != nil else {
                    model.show("A label is key=value")
                    return false
                }
                let label = String(word.prefix(64))
                if !labels.contains(label) { change(labels + [label]) }
                return true
            } remove: { word in
                change(labels.filter { $0 != word })
            }
        }
        .onChange(of: saved, initial: true) { _, now in labels = now }
        .region("machine-labels")
    }

    private func change(_ next: [String]) {
        withAnimation(.settle) { labels = next }
        Task { if await !save(next) { withAnimation(.settle) { labels = saved } } }
    }
}

private struct KeysInUse: View {
    @Environment(Client.self) private var client
    let machine: String

    private struct Used: Identifiable {
        let id: String
        let name: String
        let expiresMs: Int64
    }

    var body: some View {
        TimelineView(.periodic(from: .now, by: 30)) { _ in
            let now = Fmt.nowMs()
            let used = used(now)
            if !used.isEmpty {
                Rows("Keys in use") {
                    ForEach(used) { Cell($0.name, value: Fmt.minutesLeft($0.expiresMs, now: now)).monospacedDigit() }
                }
                .region("machine-keys")
            }
        }
        .keeps(Stores.credentials)
    }

    private func used(_ now: Int64) -> [Used] {
        var used: [Used] = []
        for key in Stores.credentials.now ?? [] {
            for lease in key.leases where lease.machineName == machine && lease.expiresMs > now {
                used.append(Used(id: "\(key.name):\(lease.run)", name: key.name, expiresMs: lease.expiresMs))
            }
        }
        return used
    }
}
