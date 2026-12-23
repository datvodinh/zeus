import AppRules
import ClientKit
import Components
import CoreFFI
import SwiftUI

@MainActor
@Observable
final class ProjectDraft {
    var name = ""
    var look = Look(hat: "classic", color: "honey", item: "")
    var chosen = ""
    let reach = Reach()
    private(set) var repo = ""
    private(set) var busy = false
    private var failed = ""
    private var filled = ""
    private var org = ""
    private var typed: String?
    @ObservationIgnored private var dressed = false

    private var owner: String { org.isEmpty ? reach.list?.owners.first ?? "" : org }
    private var slug: String { typed ?? RepoName.slug(name) }
    private var made: String { owner.isEmpty || slug.isEmpty ? "" : "\(owner)/\(slug)" }
    private var clash: Bool { repo.isEmpty && !made.isEmpty && RepoSearch.exists(reach.repos, made) }
    var repository: String { repo.isEmpty ? made : repo }

    var wrong: String { clash ? "\(repository) already exists. Pick it under Code, or use another name." : failed }

    var code: String {
        if let list = reach.list, !list.app { return "Needs the GitHub App" }
        if reach.failed { return "Couldn\u{2019}t load" }
        if !repository.isEmpty { return repository }
        return owner.isEmpty ? "Choose" : "New repository"
    }

    var fresh: RepositoryList.Fresh {
        RepositoryList.Fresh(owner: owner, name: slug, chosen: repo.isEmpty) { [weak self] made in self?.make(made) }
    }

    func dress(_ projects: [Project]) {
        guard !dressed else { return }
        dressed = true
        look = .fresh(among: projects)
    }

    func take(_ next: String) {
        repo = next
        fill(RepoName.title(next))
    }

    private func make(_ next: RepoSearch.Made) {
        repo = ""
        org = next.owner
        typed = next.name == RepoName.slug(name) ? nil : next.name
        fill(RepoName.title(next.name))
    }

    private func fill(_ title: String) {
        guard name == filled else { return }
        name = title
        filled = title
    }

    static func hosts(_ machines: [MachineVm]) -> [MachineVm] { machines.filter { $0.status == "approved" && $0.canHost } }

    func host(_ machines: [MachineVm]) -> MachineVm? {
        let hosts = Self.hosts(machines)
        return hosts.first { $0.id == chosen } ?? hosts.first { $0.online && reach.on(repo, $0.id) } ?? hosts.first { $0.online } ?? hosts.first
    }

    func ready(_ machines: [MachineVm]) -> Bool {
        !name.trimmingCharacters(in: .whitespaces).isEmpty && host(machines) != nil && !repository.isEmpty && !clash && !busy
    }

    func create(_ model: AppModel, done: @escaping (String) -> Void) {
        guard let client = model.client, let host = host(client.fleet().machines), ready(client.fleet().machines) else { return }
        busy = true
        failed = ""
        let new = Protocol_V1_ProjectCreate.with {
            $0.name = name.trimmingCharacters(in: .whitespacesAndNewlines)
            $0.repository = repository
            $0.makeRepository = repo.isEmpty
            $0.coordinatorMachine = host.id
            $0.avatar = look.key
        }
        Task {
            defer { busy = false }
            do {
                if model.debugState == "slow" { try? await Task.sleep(for: AppModel.slow) }
                let made = try await client.call(.projectCreate(new), { if case .project(let x) = $0 { x } else { nil } })
                await model.loadProjects()
                model.haptic(.success)
                done(made.project.id)
            } catch {
                failed = Self.why(error, new.repository)
            }
        }
    }

    private static func why(_ error: any Error, _ repository: String) -> String {
        guard let e = error as? BrokerError else { return "Couldn\u{2019}t start the project" }
        if e.reason == "no_host" || e.reason == "away" { return Fmt.nice(e.message) }
        return switch e.code {
        case "repository_taken": "\(repository) belongs to another project"
        case "repository_exists": "\(repository) already exists. Pick it under Code, or use another name."
        case "repository_unreachable": "The GitHub App can\u{2019}t push to \(repository)"
        case "no_github_app": "This broker has no GitHub App"
        default: "Couldn\u{2019}t start the project"
        }
    }
}
