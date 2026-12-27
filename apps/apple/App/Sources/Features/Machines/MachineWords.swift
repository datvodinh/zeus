import AppRules
import ClientKit
import CoreFFI

extension MachineVm {
    func line(_ threads: [ThreadVm] = []) -> String {
        if status == "pending" { return "Wants to join" }
        if !online { return Fmt.offSince(lastSeenMs) }
        let runs = "Runs \(Fmt.count(hostedProjects.count, "project"))"
        switch role {
        case "capability": return Fmt.count(commands.count, "command")
        case "coordinator": return runs
        default: return threads.first?.title ?? (activity == "work" ? "Working" : hostedProjects.isEmpty ? "Free" : runs)
        }
    }

    func system(_ info: Protocol_V1_Machine?) -> String {
        let cpu = info.map { $0.hasHardware ? $0.hardware.cpu : "" } ?? ""
        return [Fmt.system(os), cpu.isEmpty ? arch : cpu].filter { !$0.isEmpty }.joined(separator: ", ")
    }

    func screenCard(_ info: Protocol_V1_Machine?) -> ScreenCard { ScreenCard.of(info?.snapshots, os: os, online: online) }
}

extension Protocol_V1_Machine {
    var snapshots: SnapshotFacts? {
        guard hasScreen, screen.hasSnapshots else { return nil }
        return SnapshotFacts(state: screen.snapshots.state, reason: screen.snapshots.reason, stillMs: screen.snapshots.stillMs)
    }

    var loads: [HardwareRow] {
        Hardware.loads(
            hasHardware ? HardwareFacts(memoryBytes: hardware.memoryBytes, diskBytes: hardware.diskBytes) : nil,
            load: online && hasLoad ? LoadFacts(cpu: load.cpu, memory: load.memory, diskFreeBytes: load.diskFreeBytes) : nil)
    }
}

extension AppModel {
    var openThreads: [ThreadVm] { allThreads().filter { !$0.rested && ($0.state == "working" || $0.state == "needs_you") } }

    func threadsOn(_ client: Client) -> [String: [ThreadVm]] {
        var on: [String: [ThreadVm]] = [:]
        for thread in openThreads {
            guard let machine = client.thread(thread.id).runs.last?.machine, !machine.isEmpty else { continue }
            on[machine, default: []].append(thread)
        }
        return on.mapValues { list in list.filter(\.inTurn) + list.filter { !$0.inTurn } }
    }
}
