#if os(iOS)
    import ClientKit
    import CoreFFI
    import SwiftUI

    /// What the iPhone and iPad Machines pages read from the model.
    @MainActor
    enum PhoneMachines {
        /// The threads working on each machine: only a thread in a turn, not one that was stopped.
        static func working(_ model: AppModel, _ client: Client) -> [String: [ThreadVm]] {
            let threads = model.allThreads()
            let runs = threads.map { ThreadRun(id: $0.id, machine: client.thread($0.id).runs.last?.machine ?? "", inTurn: $0.inTurn) }
            let byId = Dictionary(threads.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
            return MachineWork.byMachine(runs).mapValues { $0.compactMap { byId[$0] } }
        }

        /// The threads that last ran on a machine, newest first.
        static func recent(_ model: AppModel, _ client: Client, machine: String, limit: Int = 3) -> [ThreadVm] {
            let mine = model.allThreads().filter { client.thread($0.id).runs.last?.machine == machine }
            return Array(mine.sorted { $0.updatedMs > $1.updatedMs }.prefix(limit))
        }

        /// The thread whose desktop on this machine was touched last, and when.
        static func agentThread(_ model: AppModel, _ client: Client, machine: String) -> (id: String, updatedMs: Int64)? {
            let ids = Set(client.fleet().desktops.filter { $0.machine == machine && !$0.thread.isEmpty }.map(\.thread))
            guard !ids.isEmpty else { return nil }
            let candidates = model.allThreads().filter { ids.contains($0.id) }.map { PictureThread(id: $0.id, updatedMs: $0.updatedMs) }
            guard let id = PictureRules.latestThread(candidates) else { return nil }
            return (id, candidates.first { $0.id == id }?.updatedMs ?? 0)
        }

        static func row(_ client: Client, _ machine: String) -> Protocol_V1_Machine? {
            client.workers.first { $0.id == machine }
        }

        /// Where the pictures of the machine's own screen stand; nil until its row says (or from an older broker).
        static func facts(_ client: Client, _ machine: String) -> SnapshotFacts? {
            guard let w = row(client, machine), w.hasScreen, w.screen.hasSnapshots else { return nil }
            let s = w.screen.snapshots
            return SnapshotFacts(state: s.state, reason: s.reason, stillMs: s.stillMs)
        }

        static var device: String { UIDevice.current.userInterfaceIdiom == .pad ? "iPad" : "iPhone" }
    }
#endif
