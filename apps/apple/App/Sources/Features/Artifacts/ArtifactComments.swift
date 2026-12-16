import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A pin on a part: how many comments it holds, a check once every one sent to the agent is answered, and a ring
/// that pulses while the agent works on one.
struct ArtifactPin: View {
    @Environment(\.accessibilityReduceMotion) private var still
    let count: Int
    let done: Bool
    let busy: Bool
    var ring = Theme.bg2
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            Group {
                if done {
                    Image(systemName: "checkmark").font(.scaled(size: 13, weight: .bold)).accessibilityHidden(true)
                } else {
                    Text(verbatim: "\(count)").font(.scaled(size: 14, weight: .semibold)).monospacedDigit()
                }
            }
            .foregroundStyle(Theme.onAccent)
            .padding(.horizontal, 7)
            .frame(minWidth: 28, minHeight: 28)
            .background(Capsule().fill(Theme.accent))
            .background(Capsule().fill(ring).padding(-3))
            .overlay {
                if busy && !still {
                    Capsule().stroke(Theme.accent, lineWidth: 1.5).padding(-4)
                        .phaseAnimator([false, true]) { v, on in
                            v.scaleEffect(on ? 1.25 : 0.9).opacity(on ? 0 : 0.7)
                        } animation: { on in
                            on ? .easeOut(duration: 1.4) : nil
                        }
                }
            }
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(ArtifactWords.pinLabel(count: count, done: done))
        .accessibilityIdentifier("comment-pin")
    }
}

/// Writes a comment on one part, kept as a note for people or sent to the thread that made the artifact, which
/// wakes up, answers it and publishes the change.
struct ArtifactComposer: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    let at: ArtifactAnchor
    let thread: String
    let sheet: Bool
    let sent: () -> Void
    let cancel: () -> Void
    @State private var text = ""
    @State private var busy = false
    @State private var err = ""
    @FocusState private var focused: Bool

    private var empty: Bool { text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }

    var body: some View {
        VStack(alignment: .leading, spacing: sheet ? 12 : 8) {
            HStack(spacing: 6) {
                Image(systemName: ArtifactWords.icon(a.kind)).font(.scaled(size: 12, weight: .semibold)).accessibilityHidden(true)
                Text(at.label).font(.scaled(size: 14, weight: .semibold)).lineLimit(1).accessibilityIdentifier("comment-anchor")
            }
            .foregroundStyle(Theme.text2)
            TextField("Comment", text: $text, axis: .vertical)
                .lineLimit(sheet ? 3...8 : 2...6)
                .font(.scaled(size: 17))
                .foregroundStyle(Theme.text)
                .padding(.horizontal, 14)
                .padding(.vertical, 10)
                .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(sheet ? Theme.fill3 : Theme.bg2))
                .focused($focused)
                .onKeyPress(.escape) {
                    cancel()
                    return .handled
                }
                .accessibilityIdentifier("comment-text")
            if !err.isEmpty {
                Text(err).font(.scaled(size: 14)).foregroundStyle(Theme.danger).accessibilityIdentifier("comment-error")
            }
            if sheet {
                agent.buttonStyle(.pillPrimaryLarge)
                note.buttonStyle(.pillLarge)
                Text("\(thread) wakes up, answers here and publishes the change.")
                    .font(.scaled(size: 13))
                    .foregroundStyle(Theme.text3)
                    .frame(maxWidth: .infinity)
                    .multilineTextAlignment(.center)
            } else {
                HStack(spacing: 8) {
                    Spacer(minLength: 0)
                    note.buttonStyle(.pill)
                    agent.buttonStyle(PillButtonStyle(kind: .main))
                }
            }
        }
        .onAppear { focused = true }
    }

    private var agent: some View {
        Button("Send to the Agent") { send(true) }
            .keyboardShortcut(.return, modifiers: .command)
            .disabled(empty || busy)
            .accessibilityIdentifier("comment-send-agent")
    }

    private var note: some View {
        Button("Just Comment") { send(false) }
            .disabled(empty || busy)
            .accessibilityIdentifier("comment-send-note")
    }

    private func send(_ toAgent: Bool) {
        let words = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !words.isEmpty, !busy else { return }
        busy = true
        err = ""
        Task {
            do {
                _ = try await client.call(
                    .artifactCommentPost(
                        .with {
                            $0.project = a.project
                            $0.name = a.name
                            $0.version = a.version
                            $0.anchor = at.anchor
                            $0.label = at.label
                            $0.text = words
                            $0.toAgent = toAgent
                        }), { if case .artifactComment(let x) = $0 { x } else { nil } })
                sent()
            } catch {
                err = (error as? BrokerError)?.message ?? "Couldn\u{2019}t send it."
            }
            busy = false
        }
    }
}

/// One part's comments, oldest first, each followed by the agent's answers; a line while the agent works on one, and
/// Show vN once a newer version addressed it.
struct ArtifactCommentThread: View {
    @Environment(AppModel.self) private var model
    let comments: [ArtifactCommentVm]
    let thread: String
    let working: Bool
    let shown: Int32
    let live: Int32
    let sheet: Bool
    let showLive: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            ForEach(comments, id: \.id) { c in
                VStack(alignment: .leading, spacing: 8) {
                    row(you(c.authorName), c.createdMs, c.text, c.toAgent ? "Sent to the agent" : "Comment only", agent: false)
                        .accessibilityIdentifier("comment")
                    ForEach(Array(c.answers.enumerated()), id: \.element.id) { i, ans in
                        VStack(alignment: .leading, spacing: 8) {
                            row(ans.authorName.isEmpty ? thread : ans.authorName, ans.createdMs, ans.text, "", agent: true)
                            if i == c.answers.count - 1 && c.answeredIn > 0 {
                                Text(verbatim: "Addressed in v\(c.answeredIn)")
                                    .font(.scaled(size: 13, weight: .semibold))
                                    .foregroundStyle(Theme.onAccent)
                                    .padding(.horizontal, 10)
                                    .frame(height: 26)
                                    .background(Capsule().fill(Theme.accent))
                            }
                        }
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("comment-answer")
                    }
                    if c.toAgent && !c.answered && working {
                        HStack(spacing: 10) {
                            ArtifactWorking()
                            Text("\(thread) is on it").font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                        }
                        .padding(.horizontal, 14)
                        .frame(minHeight: 44)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(ground))
                        .accessibilityElement(children: .combine)
                    }
                }
            }
            if live > shown && comments.contains(where: { $0.answeredIn > shown }) {
                Button("Show v\(live)", action: showLive)
                    .buttonStyle(sheet ? .pillPrimaryLarge : PillButtonStyle(kind: .main))
                    .accessibilityIdentifier("comment-show-live")
            }
        }
    }

    private var ground: Color { sheet ? Theme.bg3 : Theme.bg2 }

    private func you(_ name: String) -> String {
        name.isEmpty || name == model.authState?.name ? "You" : name
    }

    private func row(_ who: String, _ ms: Int64, _ text: String, _ foot: String, agent: Bool) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            HStack(spacing: 8) {
                Text(who).font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 0)
                Text(verbatim: Fmt.mark(ms)).font(Theme.mono(13)).foregroundStyle(Theme.text3)
            }
            Text(text).font(.scaled(size: 17)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true).textSelection(.enabled)
            if !foot.isEmpty { Text(foot).font(.scaled(size: 13)).foregroundStyle(Theme.text3).padding(.top, 2) }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(agent ? Theme.bg : ground))
        .overlay {
            if agent { RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.sep, lineWidth: 1) }
        }
        .accessibilityElement(children: .combine)
    }
}

/// The dot that pulses while the agent works on a comment.
private struct ArtifactWorking: View {
    @Environment(\.accessibilityReduceMotion) private var still

    var body: some View {
        Circle().fill(Theme.text).frame(width: 8, height: 8)
            .overlay {
                if !still {
                    Circle().stroke(Theme.text, lineWidth: 1.5).padding(-5)
                        .phaseAnimator([false, true]) { v, on in
                            v.scaleEffect(on ? 1.25 : 0.45).opacity(on ? 0 : 0.7)
                        } animation: { on in
                            on ? .easeOut(duration: 1.4) : nil
                        }
                }
            }
            .accessibilityHidden(true)
    }
}
