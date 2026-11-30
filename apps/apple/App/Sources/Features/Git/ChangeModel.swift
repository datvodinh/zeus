import ClientKit
import CoreFFI
import SwiftUI

/// A pull request, or a thread's work before it is one. `stream` is the chat or thread it was opened from, which says
/// when it changes.
enum ChangeTarget: Hashable, Codable {
    case pull(project: String, repo: String, number: Int32, stream: String)
    case work(thread: String)

    var isPull: Bool { if case .pull = self { true } else { false } }
    var title: String { isPull ? "Pull Request" : "Changes" }
}

/// What a change's pages show, kept while they are open so the diff opens with what the page before it read.
@MainActor
@Observable
final class ChangeModel {
    private static var kept: [(ChangeTarget, ChangeModel)] = []

    static func of(_ t: ChangeTarget) -> ChangeModel {
        if let i = kept.firstIndex(where: { $0.0 == t }) { return kept[i].1 }
        let m = ChangeModel(t)
        kept.append((t, m))
        if kept.count > 6 { kept.removeFirst() }
        return m
    }

    let target: ChangeTarget
    private(set) var files: [Protocol_V1_ChangedFile] = []
    private(set) var checks: [Protocol_V1_CheckRun] = []
    private(set) var denied = false
    /// The thread's work: where it was read.
    private(set) var work: Protocol_V1_ChangedFiles?
    private(set) var loaded = false
    private(set) var error = ""
    var merging = false
    private var asked: PullVm?

    private init(_ t: ChangeTarget) { target = t }

    /// The pull request as it stands: the newest of what the streams said and what GitHub answered.
    func pull(_ client: Client) -> PullVm? {
        guard case .pull(let project, let repo, let number, let stream) = target else { return nil }
        client.track(stream)
        let live = client.pulls(project).first { $0.repo == repo && $0.number == number }
        if let live, live.checkedMs >= asked?.checkedMs ?? 0 { return live }
        return asked
    }

    /// The thread that opened it, or whose work it is: the one to ask.
    func thread(_ client: Client) -> String {
        if case .work(let id) = target { return id }
        return pull(client)?.thread ?? ""
    }

    func counts(_ client: Client) -> (Int32, Int32) {
        if let p = pull(client) { return (p.additions, p.deletions) }
        return (work?.additions ?? 0, work?.deletions ?? 0)
    }

    func streams(_ client: Client) -> [String] {
        switch target {
        case .pull(let project, _, _, let stream): Array(Set([Streams.chat(project), stream, threadStream(client)])).filter { !$0.isEmpty }
        case .work(let id): [Streams.thread(id)]
        }
    }

    private func threadStream(_ client: Client) -> String {
        let t = thread(client)
        return t.isEmpty ? "" : Streams.thread(t)
    }

    func ask(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target else { return }
        var q = Protocol_V1_PrGet()
        q.project = project
        q.repo = repo
        q.number = number
        do {
            took(try await client.call(.prGet(q)) { if case .pullRequest(let x) = $0 { x } else { nil } })
        } catch {
            if pull(client) == nil { self.error = error.localizedDescription }
        }
    }

    func took(_ p: Protocol_V1_PullRequest) { asked = PullVm(p) }

    /// Every page of the files. A pull request with more than ten pages of them stops there; GitHub has the rest.
    func readFiles(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target else { return }
        var out: [Protocol_V1_ChangedFile] = []
        var page: Int32 = 1
        do {
            while page > 0, page <= 10 {
                var q = Protocol_V1_PrFiles()
                q.project = project
                q.repo = repo
                q.number = number
                q.page = page
                let r = try await client.call(.prFiles(q)) { if case .changedFiles(let x) = $0 { x } else { nil } }
                out += r.files
                page = r.nextPage
            }
            files = out
            loaded = true
            error = ""
        } catch {
            if !loaded { self.error = error.localizedDescription }
        }
    }

    func readChecks(_ client: Client) async {
        guard case .pull(let project, let repo, let number, _) = target else { return }
        var q = Protocol_V1_PrChecks()
        q.project = project
        q.repo = repo
        q.number = number
        guard let r = try? await client.call(.prChecks(q), { if case .checkRuns(let x) = $0 { x } else { nil } }) else { return }
        checks = r.checks
        denied = r.denied
    }

    func readWork(_ client: Client) async {
        guard case .work(let id) = target else { return }
        var q = Protocol_V1_ThreadDiff()
        q.thread = id
        do {
            let r = try await client.call(.threadDiff(q)) { if case .changedFiles(let x) = $0 { x } else { nil } }
            work = r
            files = r.files
            loaded = true
            error = ""
        } catch {
            if !loaded { self.error = error.localizedDescription }
        }
    }
}

extension PullVm {
    init(_ p: Protocol_V1_PullRequest) {
        self.init(
            project: p.project, repo: p.repo, number: p.number, state: p.state, files: p.files, additions: p.additions,
            deletions: p.deletions, checks: p.checks, title: p.title, url: p.url, head: p.head, base: p.base,
            headSha: p.headSha, thread: p.thread, threadTitle: p.threadTitle, checkedMs: p.checkedMs)
    }
}

/// Reads a change and keeps it current while its page shows.
struct ChangeLoads: ViewModifier {
    @Environment(Client.self) private var client
    let change: ChangeModel

    func body(content: Content) -> some View {
        let p = change.pull(client)
        content
            .task(id: change.streams(client).sorted()) { await client.watching(change.streams(client)) }
            .task { await change.ask(client) }
            .task(id: p?.headSha ?? "") { if p != nil { await change.readFiles(client) } }
            .task(id: "\(p?.headSha ?? ""):\(p?.checks ?? "")") { if p != nil { await change.readChecks(client) } }
            .task(id: saved) { await change.readWork(client) }
    }

    /// When a thread's work was last saved, and what the thread does: either can change what it has.
    private var saved: String {
        guard case .work(let id) = change.target else { return "" }
        let t = client.thread(id).thread
        return "\(t?.changes.asOfMs ?? 0):\(t?.state ?? "")"
    }
}
