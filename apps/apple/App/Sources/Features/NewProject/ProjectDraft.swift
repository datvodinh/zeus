import ClientKit
import Components
import CoreFFI
import SwiftUI

/// What New Project collects (component 54): a Mochi, a name, the coordinator's computer and, if you want, repositories.
@MainActor
@Observable
final class ProjectDraft {
    var name = ""
    var look = ""
    var tone = "2"
    /// Every repository your computers have, with the computers that have each one.
    private(set) var repos: [Protocol_V1_RepoItem] = []
    private(set) var picked: [String] = []
    /// The coordinator's computer you chose by hand; empty until you do.
    var chosen = ""
    /// The computer the coordinator will run on, whoever chose it.
    var host = ""
    private(set) var busy = false
    private(set) var failed = false
    /// The name a picked repository filled in.
    private var filled = ""

    var ready: Bool { !host.isEmpty && !name.trimmingCharacters(in: .whitespaces).isEmpty }

    /// A Mochi no other project uses, until you pick one.
    func face(_ projects: [Project]) {
        guard look.isEmpty else { return }
        let used = Set(projects.map { ProjectLook.avatar(id: $0.id, avatar: $0.avatar).look })
        let looks = ProjectLook.avatarLooks.map(\.key)
        look = looks.first { !used.contains($0) } ?? looks[projects.count % looks.count]
    }

    func load(_ client: Client) async {
        guard let r = try? await client.call(.repoList(.init()), { if case .repos(let x) = $0 { x } else { nil } }) else { return }
        repos = r.items
    }

    /// Picks a repository or lets it go. The first one names the project when you have not.
    func toggle(_ repo: String) {
        if let i = picked.firstIndex(of: repo) {
            picked.remove(at: i)
            if picked.isEmpty, name == filled {
                name = ""
                filled = ""
            }
        } else {
            picked.append(repo)
            if name.trimmingCharacters(in: .whitespaces).isEmpty {
                filled = RepoName.title(repo)
                name = filled
            }
        }
    }

    /// The coordinator's computer: yours once you choose, else one that has the first repository you picked, else the
    /// first that can host.
    func place(_ machines: [MachineVm]) {
        let can = CoordinatorRow.eligible(machines)
        if can.hosts.contains(where: { $0.id == chosen }) {
            host = chosen
            return
        }
        let has = Set(repos.first { $0.repo == picked.first }?.machines ?? [])
        host = can.hosts.first { $0.online && has.contains($0.id) }?.id ?? can.first
    }

    func create(_ model: AppModel, done: @escaping (String) -> Void) {
        guard ready, !busy, let client = model.client else { return }
        busy = true
        failed = false
        Task {
            defer { busy = false }
            do {
                if model.debugState == "slow" { try? await Task.sleep(for: AppModel.slow) }
                let r = try await client.call(
                    .projectCreate(
                        .with {
                            $0.name = name.trimmingCharacters(in: .whitespacesAndNewlines)
                            $0.repos = picked
                            $0.env = "dev"
                            $0.coordinatorMachine = host
                            $0.avatar = "\(look)-\(tone)"
                        }), { if case .project(let x) = $0 { x } else { nil } })
                await model.loadProjects()
                done(r.project.id)
            } catch {
                failed = true
            }
        }
    }
}
