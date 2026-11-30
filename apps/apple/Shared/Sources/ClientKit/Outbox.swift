import Foundation
import Observation

/// Chat messages on their way out. A message sent while the socket is down waits ("Sends when online") and goes out
/// in order once it is back. The broker gets three tries (same idempotency key); after that the bubble stays as
/// "Not sent · Tap to retry". A message with files waits as Sending until every upload is done; a failed upload makes
/// it Not sent, and retrying tries the upload again.
@MainActor
@Observable
public final class Outbox {
    public enum State: Sendable, Equatable { case queued, sending, failed }

    public struct Item: Identifiable, Equatable, Sendable {
        public let id: String
        public let project: String
        public let text: String
        /// The attachments it carries (ids in the client's attachments).
        public let files: [String]
        public var state: State
        /// The message this one replies to.
        public var replyTo = ""
    }

    public private(set) var items: [Item] = []
    @ObservationIgnored weak var client: Client?
    @ObservationIgnored private var pumping = false

    init() {}

    public func pending(_ project: String) -> [Item] {
        items.filter { $0.project == project }
    }

    /// Sends the text with the project's attachment tray.
    public func send(project: String, text: String, replyTo: String = "") {
        let files = client?.attachments.take(project) ?? []
        items.append(Item(id: "m-\(UUID().uuidString.lowercased())", project: project, text: text, files: files, state: .queued, replyTo: replyTo))
        pump()
    }

    public func retry(_ id: String) {
        guard let i = items.firstIndex(where: { $0.id == id }) else { return }
        client?.attachments.retryFailed(items[i].files)
        items[i].state = .queued
        pump()
    }

    public func delete(_ id: String) {
        for it in items where it.id == id && it.state == .failed { client?.attachments.release(it.files) }
        items.removeAll { $0.id == id && $0.state == .failed }
    }

    private func pump() {
        guard !pumping else { return }
        pumping = true
        Task { [weak self] in
            while let self, let next = self.items.first(where: { $0.state == .queued }) {
                guard let client = self.client else { break }
                if client.connection != .open || client.forceOffline {
                    try? await Task.sleep(for: .milliseconds(500))
                    continue
                }
                self.set(next.id, .sending)
                while client.attachments.uploading(next.files) {
                    try? await Task.sleep(for: .milliseconds(200))
                }
                if client.attachments.failed(next.files) {
                    self.set(next.id, .failed)
                    continue
                }
                let before = self.echoes(of: next)
                var ok = false
                for attempt in 0..<3 {
                    do {
                        try await client.send(
                            .chatSend(
                                .with {
                                    $0.project = next.project
                                    $0.text = next.text
                                    $0.replyTo = next.replyTo
                                    $0.attachments = client.attachments.refs(next.files)
                                }), idem: next.id)
                        ok = true
                        break
                    } catch {
                        if attempt < 2 { try? await Task.sleep(for: .seconds(Double(1 << attempt))) }
                    }
                }
                if ok {
                    for _ in 0..<250 where self.echoes(of: next) <= before {
                        try? await Task.sleep(for: .milliseconds(20))
                    }
                    self.items.removeAll { $0.id == next.id }
                    client.attachments.release(next.files)
                } else {
                    self.set(next.id, .failed)
                }
            }
            self?.pumping = false
        }
    }

    /// How many of your messages with this text the chat shows, so a sent bubble stays until the feed has it.
    private func echoes(of item: Item) -> Int {
        guard let client else { return 0 }
        return client.core.chat(project: item.project).items.reduce(0) { n, it in
            switch it {
            case .message(_, _, let author, _, let text, _, _, _, let files, _, _, _) where author == "human" && text == item.text && files.count == item.files.count: n + 1
            case .you(_, _, let text, _, _, _, _) where text == item.text: n + 1
            default: n
            }
        }
    }

    private func set(_ id: String, _ state: State) {
        if let i = items.firstIndex(where: { $0.id == id }) { items[i].state = state }
    }
}
