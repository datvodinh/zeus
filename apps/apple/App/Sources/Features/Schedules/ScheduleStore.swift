import ClientKit
import SwiftUI

@MainActor
@Observable
final class ScheduleStore {
    static let shared = ScheduleStore()

    private var lists: [String: [Schedule]] = [:]
    private var runs: [String: [ScheduleRun]] = [:]
    @ObservationIgnored private weak var owner: Client?
    @ObservationIgnored private var line: Task<Void, Never>?

    func list(_ project: String) -> [Schedule]? {
        let all = lists[project] ?? lists[""]?.filter { $0.project == project }
        return all?.filter { !Later.shared.isOut($0.id) }
    }

    func schedule(_ id: String, in project: String) -> Schedule? { list(project)?.first { $0.id == id } }

    func history(of s: Schedule) -> [ScheduleRun] { runs[s.id] ?? s.recent }

    func load(_ project: String, _ client: Client) async {
        if owner !== client {
            owner = client
            lists = [:]
            runs = [:]
        }
        let got = try? await client.call(.scheduleList(.with { $0.project = project })) { if case .schedules(let x) = $0 { x.schedules } else { nil } }
        guard let got, owner === client, !Task.isCancelled else { return }
        lists[project] = got.sorted { $0.comes(before: $1) }
    }

    func reload(_ client: Client) async {
        for project in lists.keys { await load(project, client) }
    }

    func loadRuns(_ id: String, _ client: Client) async {
        let got = try? await client.call(.scheduleRuns(.with { $0.id = id })) { if case .scheduleHistory(let x) = $0 { x.runs } else { nil } }
        if let got, owner === client { runs[id] = got.sorted { $0.at > $1.at } }
    }

    func edit(_ s: Schedule, _ model: AppModel, _ change: (inout Schedule) -> Void) {
        for project in lists.keys {
            guard var list = lists[project], let i = list.firstIndex(where: { $0.id == s.id }) else { continue }
            change(&list[i])
            lists[project] = list
        }
        let before = line
        guard let client = model.client, let next = schedule(s.id, in: s.project) else { return }
        line = Task {
            await before?.value
            _ = await model.run(.scheduleSet(.with { $0.schedule = next }))
            await reload(client)
        }
    }
}

extension AppModel {
    @discardableResult
    func act(on s: Schedule, _ action: String, said: String = "") async -> Bool {
        let done =
            await run(
                .scheduleAct(
                    .with {
                        $0.id = s.id
                        $0.action = action
                    })) != nil
        guard done, let client else { return false }
        await ScheduleStore.shared.reload(client)
        if !said.isEmpty { show(said) }
        return true
    }

    func remove(_ s: Schedule) {
        guard let client else { return }
        Later.shared.hold(s.id, "Deleted", model: self) {
            _ = try await client.send(
                .scheduleAct(
                    .with {
                        $0.id = s.id
                        $0.action = "delete"
                    }))
            await ScheduleStore.shared.reload(client)
        }
    }
}

struct LoadsSchedules: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    var project = ""

    func body(content: Content) -> some View {
        let streams = (project.isEmpty ? model.projects.map(\.id) : [project]).map(Streams.schedules)
        content
            .task(id: streams) { await client.watching(streams) }
            .task(id: streams.map { "\($0)@\(client.rev($0))" }) {
                if model.debugState != "cold" { await ScheduleStore.shared.load(project, client) }
            }
    }
}
