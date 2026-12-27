import AppRules
import ClientKit
import CoreFFI
import SwiftUI

@MainActor
@Observable
final class Reach {
    private(set) var list: Protocol_V1_Repositories?
    private(set) var why = ""
    private var holds: [String: Set<String>] = [:]

    var repos: [RepoSearch.Repo] {
        (list?.repositories ?? []).map { RepoSearch.Repo(name: $0.name, isPrivate: $0.private, takenBy: $0.takenBy) }
    }

    var failed: Bool { list == nil && !why.isEmpty }

    func load(_ client: Client) async {
        async let reached = client.call(.repositoryList(.init()), { if case .repositories(let x) = $0 { x } else { nil } })
        async let held = client.call(.repoList(.init()), { if case .repos(let x) = $0 { x } else { nil } })
        do {
            list = try await reached
            why = ""
        } catch {
            if !Task.isCancelled { why = error.localizedDescription }
        }
        if let r = try? await held { holds = Dictionary(r.items.map { ($0.repo, Set($0.machines)) }, uniquingKeysWith: { a, _ in a }) }
    }

    func on(_ repo: String, _ machine: String) -> Bool { holds[repo]?.contains(machine) ?? false }

    func isNear(_ repo: String) -> Bool { !(holds[repo] ?? []).isEmpty }

    func machines(_ repo: String, _ all: [MachineVm]) -> String {
        let own = all.filter { on(repo, $0.id) }
        let off = !own.isEmpty && !own.contains { $0.online }
        return (own.map(\.name) + (off ? ["offline"] : [])).joined(separator: ", ")
    }
}
