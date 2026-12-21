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

    static func request(_ q: QuestionVm, _ answers: [AnswerVm], from: String) -> Params {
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
            })
    }

    /// Sends the answer. Always Allow for a machine takes Face ID when the broker still wants it.
    static func send(_ q: QuestionVm, _ answers: [AnswerVm], from: String, model: AppModel) async {
        guard let client = model.client else { return }
        do {
            try await ApproveDraft.stepped(request(q, answers, from: from), client: client, model: model)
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

/// Files a post made (design system 30): 40 tall chips in one row, white with a hairline as anything that opens is
/// (68), "+2" for the rest.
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
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg))
            .overlay(RoundedRectangle(cornerRadius: 14, style: .continuous).strokeBorder(Theme.sep, lineWidth: 1))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("file-chip")
        .fileDrag(project: project, path: f.path)
    }
}

extension InboxView {
    /// What waits for you, each once, as the Inbox lists it: a deleted item or a held approval leaves the count at once.
    @MainActor var needsYou: Int {
        InboxItem.all(self) { InboxDeletes.shared.isOut($0) || Held.shared.ids.contains($0) || HeldAnswers.shared.held[$0] != nil }.count
    }
}
