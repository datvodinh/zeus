import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct ProjectPeek: View {
    @Environment(Client.self) private var client
    let project: Project

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 14) {
                Face(project.look, mood: project.mood, size: 62)
                Text(project.name).words(.name).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 11)
            VStack(alignment: .leading, spacing: 12) {
                ForEach(Array(last.enumerated()), id: \.offset) { _, item in line(item) }
            }
            .padding(.horizontal, 12)
            .padding(.bottom, 8)
            .frame(height: 246, alignment: .bottom)
            .frame(maxWidth: .infinity)
            .clipped()
            .mask {
                VStack(spacing: 0) {
                    LinearGradient(colors: [.clear, Theme.mask], startPoint: .top, endPoint: .bottom).frame(height: 34)
                    Theme.mask
                }
            }
        }
        .frame(width: 362)
        .background(Theme.bg2)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("project-preview")
    }

    private var last: [Item] {
        client.chat(project.id).items.filter { item in
            switch item {
            case .message(_, _, _, _, _, _, _, _, _, _, _, _, let marks): !marks.deleted
            case .question(_, _, let question): question.state == "open"
            default: false
            }
        }
        .suffix(6)
    }

    @ViewBuilder private func line(_ item: Item) -> some View {
        switch item {
        case .message(_, _, let author, _, let text, _, _, _, _, _, _, _, _):
            if author == "human" {
                Text(text)
                    .words(.chat)
                    .foregroundStyle(Theme.onAccent)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 9.5)
                    .background(Theme.accent, in: Theme.rounded(Kit.now.radius.card))
                    .padding(.leading, 40)
                    .frame(maxWidth: .infinity, alignment: .trailing)
            } else {
                PeekWords(text: text)
            }
        case .question(_, _, let question):
            PeekWords(text: question.items.first?.prompt ?? "")
        default: EmptyView()
        }
    }
}

private struct PeekWords: View {
    let text: String

    var body: some View {
        MarkdownText(text)
            .padding(.horizontal, 18)
            .padding(.vertical, 14)
            .background(Theme.fill, in: Theme.rounded(Kit.now.radius.card))
            .frame(maxWidth: .infinity, alignment: .leading)
    }
}
