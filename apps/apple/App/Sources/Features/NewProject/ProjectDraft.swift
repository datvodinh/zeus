import ClientKit
import Components
import CoreFFI
import SwiftUI

/// What New Project collects (component 54): a Mochi, a name, the coordinator's computer and the project's one GitHub
/// repository: one the broker's GitHub App reaches, or a new private one it makes.
@MainActor
@Observable
final class ProjectDraft {
    var name = ""
    var look = ""
    var tone = "2"
    /// Every repository your computers have, with the computers that have each one.
    private(set) var repos: [Protocol_V1_RepoItem] = []
    /// What the broker's GitHub App reaches; nil until the broker answers.
    private(set) var reach: Protocol_V1_Repositories?
    /// The repository chosen from the list; empty when there is none or a new one is to be made.
    private(set) var picked = ""
    /// Make a new private repository, named from the project's name.
    private(set) var make = false
    /// The coordinator's computer you chose by hand; empty until you do.
    var chosen = ""
    /// The computer the coordinator will run on, whoever chose it.
    var host = ""
    private(set) var busy = false
    private(set) var failed = ""
    /// The name a picked repository filled in.
    private var filled = ""

    var ready: Bool { !host.isEmpty && !name.trimmingCharacters(in: .whitespaces).isEmpty && !repository.isEmpty }

    /// The new repository's name: "billing-web" for "Billing web".
    var slug: String {
        let kept = name.lowercased().map { $0.isLetter || $0.isNumber || ".-_".contains($0) ? String($0) : "-" }.joined()
        return kept.split(separator: "-", omittingEmptySubsequences: true).joined(separator: "-")
    }

    /// owner/name the project will have.
    var repository: String {
        guard make else { return picked }
        guard let owner = reach?.owners.first, !slug.isEmpty else { return "" }
        return "\(owner)/\(slug)"
    }

    /// A Mochi no other project uses, until you pick one.
    func face(_ projects: [Project]) {
        guard look.isEmpty else { return }
        let used = Set(projects.map { ProjectLook.avatar(id: $0.id, avatar: $0.avatar).look })
        let looks = ProjectLook.avatarLooks.map(\.key)
        look = looks.first { !used.contains($0) } ?? looks[projects.count % looks.count]
    }

    func load(_ client: Client) async {
        if let r = try? await client.call(.repositoryList(.init()), { if case .repositories(let x) = $0 { x } else { nil } }) {
            reach = r
        }
        guard let r = try? await client.call(.repoList(.init()), { if case .repos(let x) = $0 { x } else { nil } }) else { return }
        repos = r.items
    }

    /// Chooses a repository, or lets the chosen one go. It names the project when you have not.
    func choose(_ repo: String) {
        make = false
        picked = picked == repo ? "" : repo
        rename(picked.isEmpty ? "" : RepoName.title(picked))
    }

    /// Chooses a new repository the App makes, named from the project's name.
    func makeNew() {
        make = true
        picked = ""
        rename("")
    }

    private func rename(_ title: String) {
        guard name.trimmingCharacters(in: .whitespaces).isEmpty || name == filled else { return }
        filled = title
        name = title
    }

    /// The coordinator's computer: yours once you choose, else one that has the first repository you picked, else the
    /// first that can host.
    func place(_ machines: [MachineVm]) {
        let can = CoordinatorRow.eligible(machines)
        if can.hosts.contains(where: { $0.id == chosen }) {
            host = chosen
            return
        }
        let has = Set(repos.first { $0.repo == picked }?.machines ?? [])
        host = can.hosts.first { $0.online && has.contains($0.id) }?.id ?? can.first
    }

    func create(_ model: AppModel, done: @escaping (String) -> Void) {
        guard ready, !busy, let client = model.client else { return }
        busy = true
        failed = ""
        Task {
            defer { busy = false }
            do {
                if model.debugState == "slow" { try? await Task.sleep(for: AppModel.slow) }
                let r = try await client.call(
                    .projectCreate(
                        .with {
                            $0.name = name.trimmingCharacters(in: .whitespacesAndNewlines)
                            $0.repository = repository
                            $0.makeRepository = make
                            $0.coordinatorMachine = host
                            $0.avatar = "\(look)-\(tone)"
                        }), { if case .project(let x) = $0 { x } else { nil } })
                await model.loadProjects()
                done(r.project.id)
            } catch {
                failed = Self.why(error, repository)
            }
        }
    }

    /// Why Create failed, in words: the broker's own when no computer can take the project, its refusals about a
    /// repository, else the general line.
    private static func why(_ error: Error, _ repository: String) -> String {
        if let e = error as? BrokerError, e.reason == "no_host" || e.reason == "away" { return e.message }
        return switch (error as? BrokerError)?.code {
        case "repository_taken": "\(repository) belongs to another project"
        case "repository_exists": "\(repository) exists already: choose it from the list"
        case "repository_unreachable": "The GitHub App can\u{2019}t push to \(repository)"
        case "no_github_app": "This broker has no GitHub App"
        default: "Couldn\u{2019}t create the project"
        }
    }
}
