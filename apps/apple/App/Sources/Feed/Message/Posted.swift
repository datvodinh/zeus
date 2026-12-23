import ClientKit
import DesignSystem
import SwiftUI

struct Posted: View {
    @Environment(Client.self) private var client
    @Environment(\.online) private var online
    let post: Outbox.Item

    var body: some View {
        let files = client.attachments.items(post.files)
        if !files.isEmpty {
            SentFiles(
                project: post.project,
                files: files.map { SentFile(path: $0.path.isEmpty ? $0.name : $0.path, size: $0.size, mime: $0.mime, preview: $0.preview) },
                waits: post.state != .failed)
        }
        if !post.text.isEmpty || files.isEmpty {
            Mine(
                m: MessageRef(stream: Streams.chat(post.project), id: post.id, text: post.text, mine: true, project: post.project), post: post)
        }
        if post.state == .failed {
            Under {
                Button("Not sent. Try Again") { client.outbox.retry(post.id) }
                    .buttonStyle(.press)
                    .fontWeight(.semibold)
                    .foregroundStyle(Theme.danger)
                    .accessibilityIdentifier("post-failed")
            }
        } else if !online {
            Under { Text("Sends when you\u{2019}re back online") }
        } else if files.contains(where: { if case .uploading = $0.state { true } else { false } }) {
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
            Drafts.shared[Streams.chat(post.project)] = post.text
            client?.outbox.delete(post.id)
            nav?.focusComposer += 1
        }
        .accessibilityIdentifier("post-edit")
        Divider()
        Button("Delete", role: .destructive) { client?.outbox.delete(post.id) }.accessibilityIdentifier("post-delete")
    }
}
