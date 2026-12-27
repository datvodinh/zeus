import AppRules
import ClientKit
import CoreFFI
import SwiftUI

@MainActor
@Observable
final class ChangeModel {
    private static var kept: [ChangeModel] = []

    static func of(_ target: ChangeTarget) -> ChangeModel {
        if let found = kept.first(where: { $0.target == target }) { return found }
        let made = ChangeModel(target)
        kept = kept.suffix(5) + [made]
        return made
    }

    let target: ChangeTarget
    private(set) var checks: [Protocol_V1_CheckRun] = []
    private(set) var denied = false
    private(set) var work: Protocol_V1_ChangedFiles?
    private var read = ChangeRead<Protocol_V1_ChangedFile>()
    private var asked: PullVm?
    private var answered = false

    var files: [Protocol_V1_ChangedFile] { read.files }
    var stand: ChangeRead<Protocol_V1_ChangedFile>.Stand { read.stand }

    private init(_ target: ChangeTarget) { self.target = target }

    func pull(_ client: Client) -> PullVm? {
        guard case .pull(let project, let repo, let number, let stream) = target else { return nil }
        client.track(stream)
        let live = client.pulls(project).first { $0.repo == repo && $0.number == number }
        if let live, live.checkedMs >= asked?.checkedMs ?? 0 { return live }
        return asked
    }

    func thread(_ client: Client) -> String {
        if case .work(let id) = target { return id }
        return pull(client)?.thread ?? ""
    }

    /// The pull request's own word: its files come bit by bit, and of the largest only the first ones.
    func many(_ client: Client) -> Int {
        let said = Int(pull(client)?.files ?? 0)
        return said > 0 ? said : files.count
    }

    func counts(_ client: Client) -> String {
        if let pull = pull(client) { return pull.counts }
        return GitWords.counts(work?.additions ?? 0, work?.deletions ?? 0)
    }

    func streams(_ client: Client) -> [String] {
        switch target {
        case .pull(let project, _, _, let stream):
            let thread = thread(client)
            return Set([Streams.chat(project), stream, thread.isEmpty ? "" : Streams.thread(thread)]).filter { !$0.isEmpty }.sorted()
        case .work(let id): return [Streams.thread(id)]
        }
    }

    /// What the files are read for: a commit, or a turn that was saved. None while the pull request itself is still asked for.
    func mark(_ client: Client) -> String? {
        if case .work(let id) = target {
            let thread = client.thread(id).thread
            return "\(thread?.changes.asOfMs ?? 0) \(thread?.state ?? "")"
        }
        return pull(client)?.headSha ?? (answered ? "" : nil)
    }

    func took(_ p: Protocol_V1_PullRequest) { asked = PullVm(p) }

    func ask(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target else { return }
        let params = Params.prGet(
            .with {
                $0.project = project
                $0.repo = repo
                $0.number = number
            })
        if let got = try? await client.call(params, { if case .pullRequest(let x) = $0 { x } else { nil } }) { took(got) }
        answered = true
    }

    /// Reads the files. After an error the pull request itself is asked for again first.
    func readFiles(_ client: Client, again: Bool = false) async {
        let question = read.asks()
        if again { await ask(client) }
        do {
            switch target {
            case .pull(let project, let repo, let number, _):
                let files = try await pages(client, project, repo, number)
                read.takes(files, for: question)
            case .work(let id):
                let answer = try await client.call(.threadDiff(.with { $0.thread = id })) { if case .changedFiles(let x) = $0 { x } else { nil } }
                if read.takes(answer.files, for: question) { work = answer }
            }
        } catch {
            read.fails(error.localizedDescription, for: question)
        }
    }

    private func pages(_ client: Client, _ project: String, _ repo: String, _ number: Int32) async throws -> [Protocol_V1_ChangedFile] {
        var all: [Protocol_V1_ChangedFile] = []
        var page: Int32 = 1
        while page > 0, page <= 10 {
            let params = Params.prFiles(
                .with {
                    $0.project = project
                    $0.repo = repo
                    $0.number = number
                    $0.page = page
                })
            let answer = try await client.call(params) { if case .changedFiles(let x) = $0 { x } else { nil } }
            all += answer.files
            page = answer.nextPage
            if page > 0 { read.takes(some: all) }
        }
        return all
    }

    /// The checks one by one. Without them the pull request's own word on them stands alone.
    func readChecks(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target else { return }
        let params = Params.prChecks(
            .with {
                $0.project = project
                $0.repo = repo
                $0.number = number
            })
        let answer = try? await client.call(params) { if case .checkRuns(let x) = $0 { x } else { nil } }
        if Task.isCancelled { return }
        checks = answer?.checks ?? []
        denied = answer?.denied ?? false
    }
}

extension PullVm {
    init(_ p: Protocol_V1_PullRequest) {
        self.init(
            project: p.project, repo: p.repo, number: p.number, state: p.state, files: p.files, additions: p.additions, deletions: p.deletions,
            checks: p.checks, title: p.title, url: p.url, head: p.head, base: p.base, headSha: p.headSha, thread: p.thread,
            threadTitle: p.threadTitle, checkedMs: p.checkedMs)
    }
}

struct ChangeLoads: ViewModifier {
    /// A page asks anew for another commit, and for a model that was made anew under it.
    private struct Due: Equatable {
        let change: ObjectIdentifier
        let mark: String?
    }

    @Environment(Client.self) private var client
    let change: ChangeModel

    func body(content: Content) -> some View {
        let pull = change.pull(client)
        let streams = change.streams(client)
        let due = Due(change: ObjectIdentifier(change), mark: change.mark(client))
        content
            .task(id: streams) { await client.watching(streams) }
            .task(id: due.change) { await change.ask(client) }
            .task(id: due) { if due.mark != nil { await change.readFiles(client) } }
            .task(id: "\(pull?.headSha ?? "") \(pull?.checks ?? "")") { if pull != nil { await change.readChecks(client) } }
    }
}
