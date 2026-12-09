import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// Deleting from the Inbox (design system 64): the row leaves at once, the toast says "Deleted" with Undo for every
/// delete still waiting, and each delete is sent after five seconds. A question closes without an answer; a step is denied.
@MainActor
@Observable
final class InboxDeletes {
    static let shared = InboxDeletes()

    private(set) var undoable: Set<String> = []
    private(set) var gone: Set<String> = []
    @ObservationIgnored private var timers: [String: Task<Void, Never>] = [:]

    func isOut(_ id: String) -> Bool { undoable.contains(id) || gone.contains(id) }

    func dismiss(_ q: QuestionVm, model: AppModel) {
        start(q.id, model: model) {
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
        start(a.id, model: model) {
            await model.run(
                .approvalResolve(
                    .with {
                        $0.id = a.id
                        $0.decision = "deny"
                        $0.scope = "once"
                    })) != nil
        }
    }

    func undoAll() {
        for id in undoable {
            timers[id]?.cancel()
            timers[id] = nil
        }
        withAnimation(.snappy(duration: 0.3)) { undoable = [] }
    }

    /// Forgets sent deletes once the broker's event has removed the item, so an id seen again starts fresh.
    func forget(keeping live: Set<String>) {
        let stale = gone.subtracting(live)
        if !stale.isEmpty { gone.subtract(stale) }
    }

    private func start(_ id: String, model: AppModel, send: @escaping @MainActor () async -> Bool) {
        timers[id]?.cancel()
        _ = withAnimation(.snappy(duration: 0.3)) { undoable.insert(id) }
        let n = undoable.count
        model.show(n > 1 ? "\(n) Deleted" : "Deleted", action: "Undo") { [weak self] in self?.undoAll() }
        timers[id] = Task { [weak self] in
            try? await Task.sleep(for: .seconds(MessageActions.undoSeconds))
            guard !Task.isCancelled, let self else { return }
            timers[id] = nil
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
