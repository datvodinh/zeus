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
    private(set) var files: [Protocol_V1_ChangedFile] = []
    private(set) var checks: [Protocol_V1_CheckRun] = []
    private(set) var denied = false
    private(set) var work: Protocol_V1_ChangedFiles?
    private(set) var loaded = false
    private(set) var error = ""
    private var asked: PullVm?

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

    func again(_ client: Client) async {
        error = ""
        await ask(client)
        await readFiles(client)
        await readWork(client)
    }

    func took(_ p: Protocol_V1_PullRequest) { asked = PullVm(p) }

    func ask(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target else { return }
        do {
            let params = Params.prGet(
                .with {
                    $0.project = project
                    $0.repo = repo
                    $0.number = number
                })
            took(try await client.call(params) { if case .pullRequest(let x) = $0 { x } else { nil } })
        } catch {
            if pull(client) == nil { fail(error) }
        }
    }

    func readFiles(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target, pull(client) != nil else { return }
        var all: [Protocol_V1_ChangedFile] = []
        var page: Int32 = 1
        do {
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
            }
            show(all)
        } catch {
            fail(error)
        }
    }

    func readChecks(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target else { return }
        let params = Params.prChecks(
            .with {
                $0.project = project
                $0.repo = repo
                $0.number = number
            })
        guard let answer = try? await client.call(params, { if case .checkRuns(let x) = $0 { x } else { nil } }) else { return }
        checks = answer.checks
        denied = answer.denied
    }

    func readWork(_ client: Client) async {
        guard case .work(let id) = target else { return }
        do {
            let answer = try await client.call(.threadDiff(.with { $0.thread = id })) { if case .changedFiles(let x) = $0 { x } else { nil } }
            work = answer
            show(answer.files)
        } catch {
            fail(error)
        }
    }

    private func show(_ all: [Protocol_V1_ChangedFile]) {
        files = all
        loaded = true
        error = ""
    }

    private func fail(_ why: any Error) {
        if !loaded, !(why is CancellationError) { error = why.localizedDescription }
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
    @Environment(Client.self) private var client
    let change: ChangeModel

    func body(content: Content) -> some View {
        let pull = change.pull(client)
        let streams = change.streams(client)
        content
            .task(id: streams) { await client.watching(streams) }
            .task { await change.ask(client) }
            .task(id: pull?.headSha ?? "") { if pull != nil { await change.readFiles(client) } }
            .task(id: "\(pull?.headSha ?? "") \(pull?.checks ?? "")") { if pull != nil { await change.readChecks(client) } }
            .task(id: saved) { await change.readWork(client) }
    }

    private var saved: String {
        guard case .work(let id) = change.target else { return "" }
        let thread = client.thread(id).thread
        return "\(thread?.changes.asOfMs ?? 0) \(thread?.state ?? "")"
    }
}
