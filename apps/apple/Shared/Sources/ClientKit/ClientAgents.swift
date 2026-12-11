import AppRules
import Foundation
import Wire

/// What the app shows of agents: each harness's models, and which workers say an agent is signed in. A sign-in is
/// made on the worker itself and stays there; the broker holds none.
extension Client {
    /// The harness's models as its CLI lists them; `refresh` asks the CLI again.
    public func models(_ harness: String, refresh: Bool = false) async throws -> Protocol_V1_Models {
        var m = Protocol_V1_ModelsList()
        m.harness = harness
        m.refresh = refresh
        let r = try await send(.modelsList(m))
        guard case .models(let ms)? = r.result else { return Protocol_V1_Models() }
        for x in ms.models where !x.name.isEmpty { Fmt.modelNames[x.id] = x.name }
        return ms
    }

    /// Every machine with the sign-ins its daemon found (`machine.list`), kept as `workers`.
    @discardableResult
    public func loadWorkers() async throws -> [Protocol_V1_Machine] {
        let r = try await send(.machineList(Protocol_V1_MachineList()))
        guard case .machines(let ms)? = r.result else { return workers }
        workers = ms.machines
        return ms.machines
    }

    /// Keeps `workers` current until the calling task is cancelled (use from `.task`): reads `machine.list` now, then
    /// again when a worker changes on `fleet` (a sign-in made on it, say), at most once a second.
    public func watchingWorkers() async {
        workerWatchers += 1
        _ = try? await loadWorkers()
        await watching([Streams.fleet])
        workerWatchers -= 1
    }

    func workerChanged() {
        guard workerWatchers > 0, let wait = workersPace.change(at: ProcessInfo.processInfo.systemUptime) else { return }
        Task { [weak self] in
            if wait > 0 { try? await Task.sleep(for: .seconds(wait)) }
            guard let self else { return }
            workersPace.read(at: ProcessInfo.processInfo.systemUptime)
            _ = try? await loadWorkers()
        }
    }
}
