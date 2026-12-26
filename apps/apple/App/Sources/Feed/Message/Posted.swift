import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Yours: View {
    @Environment(Client.self) private var client
    @Environment(\.feedPlace) private var place
    let turn: Turn
    var waits = false

    var body: some View {
        switch turn {
        case .item(.message(let id, _, _, _, let text, _, _, _, let files, _, _, _, let marks)):
            Sent(m: ref(id, text), files: files.map(SentFile.init), marks: marks)
        case .item(.you(let id, _, let text, _, _, let marks, let quote)):
            Sent(
                m: ref(id, text), marks: marks, quote: quote.path.isEmpty ? "" : GitWords.lines(quote.path, quote.startLine, quote.endLine),
                waits: waits)
        case .post(let post):
            Sent(m: ref(post.id, post.text), files: client.attachments.items(post.files).map(SentFile.init), post: post)
        default: EmptyView()
        }
    }

    private func ref(_ id: String, _ text: String) -> MessageRef {
        MessageRef(stream: place.stream, id: id, text: text, mine: true, project: place.project)
    }
}

extension SentFile {
    init(_ item: Attachments.Item) {
        self.init(path: item.path.isEmpty ? item.name : item.path, size: item.size, mime: item.mime, preview: item.preview)
    }
}

private struct Sent: View {
    @Environment(\.online) private var online
    let m: MessageRef
    var files: [SentFile] = []
    var marks: MarksVm?
    var quote = ""
    var waits = false
    var post: Outbox.Item?

    var body: some View {
        if !files.isEmpty { SentFiles(project: m.project, files: files, waits: post != nil) }
        if !m.text.isEmpty || files.isEmpty { Mine(m: m, marks: marks, quote: quote, waits: waits || isHeld, post: post) }
        if let post { PostLine(post: post) }
        if waits { Under { Text("Sends after this step") }.accessibilityIdentifier("sends-after-step") }
    }

    /// Words on their way look as they will once they are there, unless they have to wait for the connection.
    private var isHeld: Bool { !online && post.map { $0.state != .failed } ?? false }
}

private struct PostLine: View {
    @Environment(Client.self) private var client
    @Environment(\.online) private var online
    let post: Outbox.Item

    var body: some View {
        if post.state == .failed {
            Under {
                Button("\(Fmt.because("Not sent", post.why)). Try Again") { client.outbox.retry(post.id) }
                    .buttonStyle(.lightPress)
                    .fontWeight(.semibold)
                    .foregroundStyle(Theme.danger)
                    .accessibilityIdentifier("post-failed")
            }
        } else if !online {
            Under { Text("Sends when you\u{2019}re back online") }
        } else if client.attachments.items(post.files).contains(where: { if case .uploading = $0.state { true } else { false } }) {
            Under { Text("Uploading") }
        }
    }
}

struct PostMenu: View {
    let post: Outbox.Item
    let client: Client?
    let nav: Nav?

    var body: some View {
        Button("Try Again") { client?.outbox.retry(post.id) }.accessibilityIdentifier("post-retry")
        Button("Edit") {
            if let words = client?.outbox.take(post.id) { Drafts.shared[Streams.chat(post.project)] = words }
            nav?.focusComposer += 1
        }
        .accessibilityIdentifier("post-edit")
        Divider()
        Button("Delete", role: .destructive) { client?.outbox.delete(post.id) }.accessibilityIdentifier("post-delete")
    }
}
