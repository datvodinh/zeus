import AppRules
import CoreFFI

struct Joining: Equatable {
    let id: String
    let name: String
    let system: String
    let harnesses: [String]
    let fingerprint: String

    init(_ m: MachineVm) {
        id = m.id
        name = m.name
        system = Self.system(m.os, m.arch)
        harnesses = m.harnesses
        fingerprint = m.fingerprint
    }

    init(_ p: SetupCodeVm) {
        id = p.machine
        name = p.machineName
        system = Self.system(p.os, p.arch)
        harnesses = []
        fingerprint = ""
    }

    static func system(_ os: String, _ arch: String) -> String { [Fmt.system(os), arch].filter { !$0.isEmpty }.joined(separator: ", ") }
}

@MainActor
struct Pairing {
    let stage: PairStage
    let progress: SetupCodeVm?
    let machine: Joining?

    init(_ pair: PairCode, fleet: FleetView) {
        let p = pair.progress(fleet)
        progress = p
        if pair.isUntracked {
            machine = fleet.machines.first { $0.status == "pending" }.map(Joining.init)
            stage = machine == nil ? .waiting : .approve
            return
        }
        stage = PairStage.of(state: p?.state ?? "", failure: p?.failure ?? "", quietMs: pair.quietMs)
        machine =
            stage == .approve ? p.map { p in fleet.machines.first { $0.id == p.machine }.map(Joining.init) ?? Joining(p) } : nil
    }

    var waits: Bool { stage == .waiting || stage == .noContact }
}
