import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// Deleting from the Inbox (design system 64): an item folds to "Deleted · Undo" at once, and the delete is sent after
/// the same five seconds of Undo a deleted message gets. A question closes without an answer; a setup step is denied.
@MainActor
@Observable
final class InboxDeletes {
    static let shared = InboxDeletes()

    private(set) var undoable: Set<String> = []
    private(set) var gone: Set<String> = []
    @ObservationIgnored private var timers: [String: Task<Void, Never>] = [:]

    func isOut(_ id: String) -> Bool { undoable.contains(id) || gone.contains(id) }

    func dismiss(_ q: QuestionVm, model: AppModel) {
        start(q.id) {
            await model.run(
                .questionAnswer(
                    .with {
                        $0.id = q.id
                        $0.from = "inbox"
                        $0.dismiss = true
                    })) != nil
        }
    }

    func deny(_ a: ApprovalVm, model: AppModel) {
        start(a.id) {
            await model.run(
                .approvalResolve(
                    .with {
                        $0.id = a.id
                        $0.decision = "deny"
                        $0.scope = "once"
                    })) != nil
        }
    }

    func undo(_ id: String) {
        guard undoable.contains(id) else { return }
        timers[id]?.cancel()
        timers[id] = nil
        _ = withAnimation(.easeOut(duration: 0.25)) { undoable.remove(id) }
    }

    /// Forgets sent deletes once the broker's event has removed the item, so an id seen again starts fresh.
    func forget(keeping live: Set<String>) {
        let stale = gone.subtracting(live)
        if !stale.isEmpty { gone.subtract(stale) }
    }

    private func start(_ id: String, send: @escaping @MainActor () async -> Bool) {
        timers[id]?.cancel()
        _ = withAnimation(.easeOut(duration: 0.25)) { undoable.insert(id) }
        timers[id] = Task { [weak self] in
            try? await Task.sleep(for: .seconds(MessageActions.undoSeconds))
            guard !Task.isCancelled, let self else { return }
            self.timers[id] = nil
            withAnimation(.easeOut(duration: 0.25)) {
                self.undoable.remove(id)
                self.gone.insert(id)
            }
            if !(await send()) {
                _ = withAnimation(.easeOut(duration: 0.25)) { self.gone.remove(id) }
            }
        }
    }
}

/// Where a deleted Inbox item was, for its five seconds of Undo: "Deleted · Undo", as a deleted message reads.
struct InboxDeletedLine: View {
    let id: String
    var tall = false

    var body: some View {
        HStack(spacing: 6) {
            Text("Deleted").foregroundStyle(Theme.text3)
            Text(verbatim: "\u{00B7}").foregroundStyle(Theme.text3)
            Button("Undo") { InboxDeletes.shared.undo(id) }
                .buttonStyle(.plain)
                .fontWeight(.semibold)
                .foregroundStyle(Theme.text)
                .accessibilityIdentifier("inbox-undo")
        }
        .font(.scaled(size: 16))
        .frame(height: tall ? 52 : 22)
        .frame(maxWidth: .infinity, alignment: .trailing)
        .padding(.horizontal, tall ? 18 : 6)
        .transition(.opacity)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("inbox-deleted")
    }
}
