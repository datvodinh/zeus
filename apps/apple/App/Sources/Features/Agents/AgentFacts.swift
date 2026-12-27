import AppRules
import ClientKit
import CoreFFI
import SwiftUI

typealias CoordinatorHost = Protocol_V1_CoordinatorHost

struct AgentFacts: Identifiable {
    struct There: Identifiable {
        let id: String
        let name: String
        let sign: Protocol_V1_MachineSignIn?
    }

    let harness: String
    let record: Protocol_V1_Agent
    let on: [There]
    let off: [MachineVm]
    let session: Limit?
    let week: Limit?
    let key: UsageVm?
    let place: AgentPlace

    var id: String { harness }
    var name: String { Fmt.harness(harness) }
    var isHost: Bool { place.host != nil }
    /// It is on a machine, and nothing says yet what it has used.
    var unread: Bool { !on.isEmpty && session == nil && week == nil && key == nil }
}

extension AppModel {
    var hosts: [CoordinatorHost] { settings?.coordinatorHosts ?? [] }

    func agents(_ client: Client, now: Int64 = Fmt.nowMs()) -> [AgentFacts]? {
        let fleet = client.fleet()
        guard let records = Stores.agents.now, let settings, fleet.loaded else { return nil }
        let joined = fleet.machines.filter { $0.status == "approved" }
        guard joined.isEmpty || !client.workers.isEmpty else { return nil }
        return AgentPlace.order
            .map { harness in
                let record = records.first { $0.harness == harness } ?? .fresh(harness, settings)
                return AgentFacts(harness, record, hosts: hosts, joined: joined, client: client, usage: fleet.usage, now: now)
            }
            .filter { $0.harness != "computer-use" || !$0.record.id.isEmpty || !$0.on.isEmpty || !$0.off.isEmpty }
            .enumerated()
            .sorted { ($0.element.place.rank, $0.offset) < ($1.element.place.rank, $1.offset) }
            .map(\.element)
    }

    func save(_ record: Protocol_V1_Agent, _ change: (inout Protocol_V1_Agent) -> Void) {
        guard let client else { return }
        var next = record
        change(&next)
        let list = (Stores.agents.now ?? []).filter { $0.harness != next.harness } + [next]
        let params = Params.agentSet(.with { $0.agent = next })
        Task {
            do { try await Stores.agents.change(client, to: list) { _ = try await client.send(params) } } catch { show(error.localizedDescription) }
        }
    }

    func save(hosts: [CoordinatorHost]) { changeSettings { $0.coordinatorHosts = hosts } }
}

extension CoordinatorHost {
    init(_ harness: String, model: String = "") {
        self.init()
        self.harness = harness
        self.model = model
    }

    static var order: HostOrder<Self> { HostOrder(harness: \.harness, new: { Self($0) }) }
}

extension Protocol_V1_Agent {
    fileprivate static func fresh(_ harness: String, _ settings: AppSettings) -> Self {
        let free = settings.agentMode != "ask_every"
        return .with {
            $0.harness = harness
            $0.maxParallel = settings.maxParallelPerSubscription > 0 ? settings.maxParallelPerSubscription : 3
            $0.autoTests = free
            $0.autoEdits = free
        }
    }
}

extension AgentFacts {
    @MainActor fileprivate init(
        _ harness: String, _ record: Protocol_V1_Agent, hosts: [CoordinatorHost], joined: [MachineVm], client: Client, usage: [UsageVm], now: Int64
    ) {
        let on = joined.filter { $0.harnesses.contains(harness) }.map { There(id: $0.id, name: $0.name, sign: client.info($0.id)?.signIn(harness)) }
        let off = joined.filter { $0.keptOff(client.info($0.id)).contains(harness) }
        let plan = usage.first { $0.login == "\(harness):subscription" }
        var place = AgentPlace()
        place.host = hosts.firstIndex { $0.harness == harness }
        if let host = place.host {
            place.noLogin = hosts[host].noLogin
            if host > 0 {
                let before = hosts[host - 1]
                place.before = before.harness == harness ? Fmt.model(before.model) : AgentPlace.short(before.harness)
            }
        }
        place.on = on.map(\.name)
        place.signed = on.filter { $0.sign?.state == "yes" }.map(\.name)
        place.found = off.map(\.name)
        place.out = !on.isEmpty && SignInSheet.signsIn(harness) && on.allSatisfy { $0.sign?.state == "no" }
        if let plan, plan.status == "limited", plan.resetsMs > now { place.until = plan.resetsMs }
        func limit(_ name: String) -> Limit? {
            plan?.windows.first { $0.name == name }.map { Limit(used: $0.utilization, resetsMs: $0.resetsMs, now: now) }
        }
        self.init(
            harness: harness, record: record, on: on, off: off, session: limit("session"), week: limit("week"),
            key: usage.first { $0.login == "\(harness):api_key" }, place: place)
    }
}

struct WatchesAgents: ViewModifier {
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model

    func body(content: Content) -> some View {
        content
            .keeps(Stores.agents)
            .task { await client.watchingWorkers() }
            .task { if model.settings == nil { await model.loadSettings() } }
            .background { ForEach(Array(Set(model.hosts.map(\.harness))).sorted(), id: \.self) { Color.clear.loadsModels($0) } }
    }
}
