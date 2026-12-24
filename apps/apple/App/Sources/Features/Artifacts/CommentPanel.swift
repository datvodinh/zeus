import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI

struct CommentPanel: View {
    let at: PartRef
    let a: ArtifactVm
    let live: ArtifactVm
    let comments: [ArtifactCommentVm]
    let thread: String
    let look: Look?
    let showLive: () -> Void

    var body: some View {
        if Kit.wide {
            VStack(alignment: .leading, spacing: 10) {
                Text(at.label)
                    .words(.strong)
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .padding(.horizontal, 4)
                    .accessibilityAddTraits(.isHeader)
                    .accessibilityIdentifier("comment-anchor")
                if !comments.isEmpty { UpTo(320) { talk } }
                newer
                CommentField(a: a, at: at).id(at.anchor)
            }
            .padding(EdgeInsets(top: 16, leading: 12, bottom: 12, trailing: 12))
            .frame(width: Kit.pick(340, pad: 380, mac: 340))
            .environment(\.ground, .sheet)
            .environment(\.reading, .pane)
            .presentationBackground(Theme.sheet)
            .region("comments")
        } else {
            SheetPage(at.label) {
                if !comments.isEmpty { talk }
                newer
                CommentField(a: a, at: at).id(at.anchor)
            }
            .region("comments")
        }
    }

    private var talk: some View { Talk(comments: comments, thread: thread, look: look, named: at.anchor.isEmpty) }

    @ViewBuilder private var newer: some View {
        if live.version > a.version, comments.contains(where: { $0.answeredIn > a.version }) {
            Button("Show v\(live.version)", action: showLive)
                .buttonStyle(Kit.wide ? .main.small : .main.wide)
                .accessibilityIdentifier("comment-show-live")
        }
    }
}

private struct CommentField: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    let at: PartRef
    @State private var text = ""
    @State private var toAgent = true
    @State private var wrong = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            AnswerField(placeholder: "Comment", text: $text, id: "comment-text", focuses: true) { said in Task { await send(said) } }
            if !wrong.isEmpty {
                Text(wrong).words(.sub).foregroundStyle(Theme.danger).padding(.horizontal, 4).accessibilityIdentifier("comment-error")
            }
            Toggle(isOn: $toAgent) { Text("Tell the agent").foregroundStyle(Theme.text2) }
                .toggleStyle(.app)
                .padding(.horizontal, 4)
                .accessibilityIdentifier("comment-to-agent")
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("comment-composer")
    }

    private func send(_ said: String) async {
        wrong = ""
        do {
            _ = try await client.send(.artifactCommentPost(.with { $0.on(a, at.anchor, at.label, said, toAgent: toAgent) }))
            if text.trimmingCharacters(in: .whitespacesAndNewlines) == said { text = "" }
        } catch {
            wrong = ArtifactLoad.words(error)
        }
    }
}
