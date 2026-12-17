import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The 26 tall capsule of the chips in a row (design system 55), white with a hairline as anything that opens is
/// (68); in a sentence `NamedText` draws the same one.
private struct GitCapsule: ViewModifier {
    func body(content: Content) -> some View {
        content
            .lineLimit(1)
            .padding(.leading, 7)
            .padding(.trailing, 10)
            .frame(height: CGFloat(26).grown)
            .background(Capsule().fill(Theme.bg))
            .overlay(Capsule().strokeBorder(Theme.sep, lineWidth: 1))
            .contentShape(Capsule())
    }
}

/// A pull request: its mark and number, and nothing else. Opens its page.
struct PullChip: View {
    @Environment(Nav.self) private var nav
    @Environment(\.gitPlace) private var place
    let repo: String
    let number: Int32

    var body: some View {
        let state = place.pulls.first { $0.repo == repo && $0.number == number }?.state ?? ""
        Button {
            nav.open(.change(.pull(project: place.project, repo: repo, number: number, stream: place.stream)))
        } label: {
            HStack(spacing: 6) {
                GitMark(state: state)
                Text(verbatim: "#\(number)").font(Theme.mono(17, .medium)).foregroundStyle(Theme.text)
            }
            .modifier(GitCapsule())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Pull request #\(number)" + (state.isEmpty ? "" : ", \(GitMark.word(state))"))
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("pull-chip")
    }
}

/// How much a thread changes. Opens its work before it is a pull request.
struct ChangesChip: View {
    @Environment(Nav.self) private var nav
    let thread: String
    let changes: ChangesVm

    var body: some View {
        let files = GitWords.files(changes.files)
        let counts = GitWords.counts(changes.additions, changes.deletions)
        Button {
            nav.open(.change(.work(thread: thread)))
        } label: {
            HStack(spacing: 6) {
                Image(systemName: "plus.forwardslash.minus")
                    .font(.scaled(size: 14, weight: .semibold))
                    .foregroundStyle(Theme.text2)
                    .frame(width: CGFloat(16).grown, height: CGFloat(16).grown)
                Text(files).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                Text(verbatim: counts).font(Theme.mono(17)).foregroundStyle(Theme.text2)
            }
            .modifier(GitCapsule())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(files) \(counts)")
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("changes-chip")
    }
}

/// Under a thread's last message: the pull requests it opened, then how much it changes, 12 apart.
struct GitRow: View {
    @Environment(\.gitPlace) private var place
    let thread: ThreadVm

    var body: some View {
        let opened = place.pulls.filter { $0.thread == thread.id }
        if !opened.isEmpty || thread.changes.files > 0 {
            WrapChips(spacing: 12) {
                ForEach(opened, id: \.key) { PullChip(repo: $0.repo, number: $0.number) }
                if thread.changes.files > 0 { ChangesChip(thread: thread.id, changes: thread.changes) }
            }
            .region("git-row")
        }
    }
}

extension PullVm {
    /// How a message names it: `owner/name#142`.
    var key: String { "\(repo)#\(number)" }
}

/// The file and lines a message is about: in the input bar with an ×, and on the message once sent.
struct QuoteChip: View {
    let path: String
    let from: Int32
    let to: Int32
    var drop: (() -> Void)?

    var body: some View {
        HStack(spacing: 8) {
            Text(GitWords.name(path))
                .font(.scaled(size: 15, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .truncationMode(.middle)
            Text(verbatim: from == to ? "\(from)" : "\(from)\u{2013}\(to)")
                .font(Theme.mono(15, .medium))
                .foregroundStyle(Theme.text)
                .fixedSize()
                .padding(.horizontal, 12)
                .frame(height: 32)
                .background(Capsule().fill(Theme.overlay(0.12)))
            if let drop {
                Button(action: drop) {
                    Image(systemName: "xmark").font(.scaled(size: 12, weight: .bold)).foregroundStyle(Theme.text2)
                        .frame(width: 24, height: 24)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Remove the lines")
                .accessibilityIdentifier("quote-drop")
            }
        }
        .padding(.leading, 12)
        .padding(.trailing, drop == nil ? 0 : 6)
        .frame(height: 32)
        .background(Capsule().fill(Theme.overlay(0.1)))
        .accessibilityElement(children: .contain)
        .accessibilityLabel("\(GitWords.name(path)) \(from)\u{2013}\(to)")
        .accessibilityIdentifier("quote-chip")
    }
}

/// The lines you asked a thread about, by thread, waiting in its input bar until you send or drop them.
@MainActor
@Observable
final class Quotes {
    static let shared = Quotes()
    var held: [String: Protocol_V1_Quote] = [:]
    /// The thread you just asked: its input bar takes the keyboard once its page is back on screen.
    var asked = ""

    func ask(_ thread: String, _ q: Protocol_V1_Quote?) {
        held[thread] = q
        asked = thread
    }
}
