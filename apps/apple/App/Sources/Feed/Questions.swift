import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Answers held for 5 s so Undo can take them back before they reach the broker (design system 29).
@MainActor
@Observable
final class HeldAnswers {
    static let shared = HeldAnswers()
    private(set) var held: [String: [AnswerVm]] = [:]
    /// Answers the broker didn't take: the panel says so in its footer, with Retry.
    private(set) var failed: [String: [AnswerVm]] = [:]
    @ObservationIgnored private var tasks: [String: Task<Void, Never>] = [:]

    func hold(_ q: QuestionVm, _ answers: [AnswerVm], from: String, model: AppModel) {
        held[q.id] = answers
        model.haptic(.success)
        tasks[q.id]?.cancel()
        tasks[q.id] = Task { [weak self] in
            try? await Task.sleep(for: .seconds(5))
            guard !Task.isCancelled else { return }
            await Self.send(q, answers, from: from, model: model)
            self?.tasks[q.id] = nil
        }
    }

    func retry(_ q: QuestionVm, from: String, model: AppModel) {
        guard let answers = failed[q.id] else { return }
        failed[q.id] = nil
        held[q.id] = answers
        Task { await Self.send(q, answers, from: from, model: model) }
    }

    func undo(_ id: String) {
        tasks[id]?.cancel()
        tasks[id] = nil
        held[id] = nil
    }

    func clear(_ id: String) {
        failed[id] = nil
        guard tasks[id] == nil else { return }
        held[id] = nil
    }

    static func send(_ q: QuestionVm, _ answers: [AnswerVm], from: String, model: AppModel) async {
        guard let client = model.client else { return }
        do {
            try await client.send(
                .questionAnswer(
                    .with {
                        $0.id = q.id
                        $0.from = from
                        $0.answers = answers.map { a in
                            Protocol_V1_QuestionAnswerItem.with {
                                $0.chosen = a.chosen
                                $0.text = a.text
                            }
                        }
                    }))
        } catch {
            shared.held[q.id] = nil
            shared.failed[q.id] = answers
        }
    }
}

extension EnvironmentValues {
    /// Tells the chat whether a question's panel is on screen, for the jump capsule.
    @Entry var questionSeen: (@MainActor @Sendable (String, Bool) -> Void)?
}

/// An option row pressed: raised2 under the finger.
struct RowPress: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(configuration.isPressed ? Theme.bg4 : .clear))
    }
}

/// The line above a thread's post or ask (design system 28): a 2 pt curve, the title and the meta. A thread that asks
/// shows "<title> asks" in text color after the white square.
struct Connector: View {
    @Environment(Nav.self) private var nav
    let thread: String
    let title: String
    let meta: String
    var asking = false
    var id = "connector"
    /// Set when the line hangs under the coordinator's bubble that started the thread (design system 67): the curve
    /// comes down into it, this state leads the title, and the meta sits at the far edge (three dots while it runs).
    var hung: Mark?

    var body: some View {
        Button {
            if !thread.isEmpty { nav.open(.thread(thread)) }
        } label: {
            HStack(spacing: 8) {
                ConnectorCurve(down: hung != nil)
                    .stroke(Theme.bg4, style: StrokeStyle(lineWidth: 2, lineCap: .round))
                    .frame(width: 22, height: 14)
                    .padding(.leading, 4)
                    .offset(y: hung == nil ? 1 : -6)
                if asking {
                    RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.accent).frame(width: 9, height: 9)
                } else if let hung, hung != .none {
                    MarkGlyph(mark: hung).foregroundStyle(Theme.text2)
                }
                Text(asking ? "\(title) asks" : title)
                    .font(.scaled(size: 16, weight: .semibold))
                    .foregroundStyle(asking ? Theme.text : Theme.text2)
                    .lineLimit(1)
                if hung != nil { Spacer(minLength: 0) }
                if hung == .running {
                    Dots(.wave, size: 5)
                } else {
                    Theme.timed(meta, 16).font(.scaled(size: 16)).foregroundStyle(Theme.text3).lineLimit(1).layoutPriority(1)
                }
                if hung == nil { Spacer(minLength: 0) }
            }
            .frame(height: 24)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .threadLinkMenu(thread)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(id)
    }
}

/// A thread the coordinator started without naming it in its words: its connector, with what it is doing now.
struct ThreadLine: View {
    let thread: ThreadVm
    /// Right under the coordinator's message that started it.
    var hung = false

    private var meta: String {
        if thread.rested { return ThreadWords.done(thread) }
        return switch thread.state {
        case "working": "working"
        case "needs_you": "now"
        case "failed": "failed"
        case "paused": "paused"
        default: "starting"
        }
    }

    var body: some View {
        let state: Mark = thread.rested ? .done : thread.mark
        VStack(alignment: .leading, spacing: 6) {
            Connector(
                thread: thread.id, title: thread.title, meta: meta, asking: thread.state == "needs_you", id: "thread-chip",
                hung: hung ? state : nil
            )
            .accessibilityLabel(thread.state == "needs_you" ? "\(thread.title), needs you" : "\(thread.title), \(meta)")
            // A thread that waits for a computer's sign-in offers it under its line, as the web's chat does.
            OpenSignIn(thread: thread).padding(.leading, 22)
        }
    }
}

/// The connector's curve (22 × 14): up from the post's edge, then right into the title, as `M1 13 V11 a10 10 0 0 1 10 -10 h10`.
/// Down, it hangs from the bubble above instead: `M1 0 V3 a10 10 0 0 0 10 10 h10`.
struct ConnectorCurve: Shape {
    var down = false

    func path(in r: CGRect) -> Path {
        var p = Path()
        if down {
            p.move(to: CGPoint(x: r.minX + 1, y: r.minY))
            p.addLine(to: CGPoint(x: r.minX + 1, y: r.minY + 3))
            p.addArc(center: CGPoint(x: r.minX + 11, y: r.minY + 3), radius: 10, startAngle: .degrees(180), endAngle: .degrees(90), clockwise: true)
            p.addLine(to: CGPoint(x: r.minX + 21, y: r.minY + 13))
            return p
        }
        p.move(to: CGPoint(x: r.minX + 1, y: r.minY + 13))
        p.addLine(to: CGPoint(x: r.minX + 1, y: r.minY + 11))
        p.addArc(center: CGPoint(x: r.minX + 11, y: r.minY + 11), radius: 10, startAngle: .degrees(180), endAngle: .degrees(270), clockwise: false)
        p.addLine(to: CGPoint(x: r.minX + 21, y: r.minY + 1))
        return p
    }
}

/// Files a post made (design system 30): 40 tall chips in one row, "+2" for the rest.
struct FileChips: View {
    @Environment(\.openFile) private var openFile
    let project: String
    let files: [FileRefVm]

    var body: some View {
        if !files.isEmpty {
            ViewThatFits(in: .horizontal) {
                ForEach((1...files.count).reversed(), id: \.self) { n in
                    HStack(spacing: 8) {
                        ForEach(files.prefix(n), id: \.path) { chip($0) }
                        if n < files.count {
                            Text("+\(files.count - n)")
                                .font(.scaled(size: 17, weight: .medium))
                                .foregroundStyle(Theme.text2)
                                .padding(.horizontal, 12)
                                .frame(height: 40)
                                .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg3))
                        }
                    }
                    .fixedSize()
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.top, 4)
        }
    }

    private func chip(_ f: FileRefVm) -> some View {
        Button {
            openFile?(FileOpen(project: project, path: f.path))
        } label: {
            HStack(spacing: 8) {
                Image(systemName: "doc.text").font(.scaled(size: 16)).foregroundStyle(Theme.text2).accessibilityHidden(true)
                Text((f.path as NSString).lastPathComponent)
                    .font(.scaled(size: 17, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
            }
            .padding(.leading, 10)
            .padding(.trailing, 14)
            .frame(height: 40)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg3))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("file-chip")
        .fileDrag(project: project, path: f.path)
    }
}

extension InboxView {
    /// What waits for you, each once, as the Inbox lists it: a deleted item or a held approval leaves the count at once.
    @MainActor var needsYou: Int {
        InboxItem.all(self) { InboxDeletes.shared.isOut($0) || Held.shared.ids.contains($0) }.count
    }
}
