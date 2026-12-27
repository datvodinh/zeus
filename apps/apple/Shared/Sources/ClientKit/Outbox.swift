import CoreFFI
import Foundation
import Observation

/// Chat messages on their way out, in order once the socket is up. Three tries, each with the item's id as `client_id`
/// so the chat posts it once, then it is "Not sent". Files upload first; a failed upload makes it Not sent, and
/// retrying uploads again.
@MainActor
@Observable
public final class Outbox {
    public enum State: Sendable, Equatable { case queued, sending, sent, failed }

    public struct Item: Identifiable, Equatable, Sendable {
        public let id: String
        public let project: String
        public let text: String
        public let files: [String]
        public let at: Int64
        public var state: State
        /// Why it was not sent, in the words of whatever refused it.
        public internal(set) var why = ""
        public var replyTo = ""
        var after = ""
        var accepted = ""
    }

    public private(set) var items: [Item] = []
    private var names: [String: String] = [:]
    @ObservationIgnored weak var client: Client?
    @ObservationIgnored private var pumping = false

    init() {}

    public func pending(_ project: String) -> [Item] {
        items.filter { $0.project == project }
    }

    public func key(_ message: String) -> String { names[message] ?? message }

    public func landed(_ project: String, in feed: [CoreFFI.Item]) -> [String: String] {
        var found: [String: String] = [:]
        for post in items where post.project == project {
            if let real = echo(of: post, in: feed, taken: found) { found[real] = post.id }
        }
        return found
    }

    public func send(project: String, text: String, replyTo: String = "") {
        let files = client?.attachments.take(project) ?? []
        items.append(
            Item(
                id: "m-\(UUID().uuidString.lowercased())", project: project, text: text, files: files,
                at: Int64(Date().timeIntervalSince1970 * 1000), state: .queued, replyTo: replyTo,
                after: client?.chat(project).items.last?.itemId ?? ""))
        pump()
    }

    public func retry(_ id: String) {
        guard let i = items.firstIndex(where: { $0.id == id }) else { return }
        client?.attachments.retryFailed(items[i].files)
        items[i].state = .queued
        items[i].why = ""
        pump()
    }

    public func take(_ id: String) -> String? {
        guard let it = items.first(where: { $0.id == id && $0.state == .failed }) else { return nil }
        client?.attachments.giveBack(it.files)
        items.removeAll { $0.id == id }
        return it.text
    }

    public func delete(_ id: String) {
        for it in items where it.id == id && it.state == .failed { client?.attachments.release(it.files) }
        items.removeAll { $0.id == id && $0.state == .failed }
    }

    private func pump() {
        guard !pumping else { return }
        pumping = true
        Task { [weak self] in
            while let self, let next = items.first(where: { $0.state == .queued }) {
                guard let client else { break }
                if client.connection != .open || client.forceOffline {
                    try? await Task.sleep(for: .milliseconds(500))
                    continue
                }
                set(next.id, .sending)
                while client.attachments.uploading(next.files) {
                    try? await Task.sleep(for: .milliseconds(200))
                }
                let stuck = client.attachments.failure(next.files)
                if let stuck { say(next.id, stuck) }
                let sent = stuck == nil ? await deliver(next, client) : false
                guard sent else {
                    set(next.id, .failed)
                    continue
                }
                set(next.id, .sent)
                await land(next.id, client)
                client.attachments.release(next.files)
            }
            self?.pumping = false
        }
    }

    private func deliver(_ post: Item, _ client: Client) async -> Bool {
        for attempt in 0..<3 {
            if attempt > 0 {
                try? await Task.sleep(for: .seconds(Double(1 << (attempt - 1))))
                if arrived(post.id, client) != nil { return true }
            }
            let answer = await tell(
                post.id, client,
                .chatSend(
                    .with {
                        $0.project = post.project
                        $0.text = post.text
                        $0.replyTo = post.replyTo
                        $0.clientID = post.id
                        $0.attachments = client.attachments.refs(post.files)
                    }))
            guard let answer else { continue }
            if case .accepted(let taken)? = answer.result, let i = items.firstIndex(where: { $0.id == post.id }) { items[i].accepted = taken.id }
            return true
        }
        return arrived(post.id, client) != nil
    }

    private func tell(_ id: String, _ client: Client, _ params: Params) async -> Response? {
        do {
            return try await client.send(params)
        } catch {
            say(id, error.localizedDescription)
            return nil
        }
    }

    private func say(_ id: String, _ why: String) {
        if let i = items.firstIndex(where: { $0.id == id }) { items[i].why = why }
    }

    private func land(_ id: String, _ client: Client) async {
        for _ in 0..<250 {
            if let real = arrived(id, client) {
                names[real] = id
                break
            }
            try? await Task.sleep(for: .milliseconds(20))
        }
        items.removeAll { $0.id == id }
    }

    private func arrived(_ id: String, _ client: Client) -> String? {
        guard let post = items.first(where: { $0.id == id }) else { return nil }
        return echo(of: post, in: client.chat(post.project).items)
    }

    private func echo(of post: Item, in feed: [CoreFFI.Item], taken: [String: String] = [:]) -> String? {
        guard post.state == .sending || post.state == .sent else { return nil }
        let from = feed.lastIndex { $0.itemId == post.after }.map { $0 + 1 } ?? 0
        return feed[from...].first { it in
            guard case .message(let id, _, "human", _, let text, _, _, _, let files, _, _, _, _) = it else { return false }
            if !post.accepted.isEmpty { return id == post.accepted }
            return text == post.text && files.count == post.files.count && names[id] == nil && taken[id] == nil
        }?.itemId
    }

    private func set(_ id: String, _ state: State) {
        if let i = items.firstIndex(where: { $0.id == id }) { items[i].state = state }
    }
}
