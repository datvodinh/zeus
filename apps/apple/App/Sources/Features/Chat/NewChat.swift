import ClientKit
import DesignSystem
import SwiftUI

/// A project's chat before its first message (component 54): its Mochi, its name, its repositories and the
/// coordinator's computer, and three first messages to send with a tap. The Mochi and the name keep their place
/// whatever is under them.
struct NewChat: View {
    let project: Project
    /// The coordinator's computer, by name.
    let host: String
    let away: Bool
    let send: (String) -> Void

    private var starts: [String] {
        project.repos.isEmpty
            ? ["What can you do?", "Help me plan something", "Look something up"]
            : ["Look around the code", "Run the tests", "What changed this week?"]
    }

    var body: some View {
        VStack(spacing: 0) {
            ViewThatFits(in: .vertical) {
                hello(face: true)
                hello(face: false)
                Color.clear
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            #if os(macOS)
                FirstCapsules(starts: away ? [] : starts, send: send)
                    .frame(height: 40, alignment: .bottom)
                    .padding(.bottom, 14)
            #else
                FirstMessages(starts: away ? [] : starts, send: send)
                    .frame(minHeight: CGFloat(184).grown, alignment: .bottom)
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.bottom, 16)
            #endif
        }
        .region("new-chat")
    }

    private func hello(face: Bool) -> some View {
        VStack(spacing: 0) {
            if face { MochiAvatar(project: project, size: CGFloat(128).kit).padding(.bottom, 18) }
            Text(project.name)
                .font(.scaled(size: 24, weight: .semibold))
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .lineLimit(2)
                .accessibilityIdentifier("new-chat-name")
            HStack(spacing: 7) {
                let repos = RepoName.line(project.repos)
                if !repos.isEmpty { Text(repos).truncationMode(.middle) }
                if !repos.isEmpty, !host.isEmpty { Text("\u{00B7}").foregroundStyle(Theme.text3) }
                if !host.isEmpty { Text(host).layoutPriority(1) }
            }
            .font(.scaled(size: 17))
            .foregroundStyle(Theme.text2)
            .lineLimit(1)
            .padding(.top, 6)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("new-chat-line")
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.vertical, 8)
    }
}
