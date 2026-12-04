import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Approvals held for 5 s so Undo can take them back before they're sent, and the rows you just decided, kept in
/// place as a result line until 5 s pass with no touch, then collapsed together.
@MainActor
@Observable
final class Held {
    static let shared = Held()
    struct Settled {
        let approval: ApprovalVm
        let word: String
    }

    private(set) var ids: Set<String> = []
    private(set) var settled: [String: Settled] = [:]
    @ObservationIgnored private var tasks: [String: Task<Void, Never>] = [:]
    @ObservationIgnored private var collapse: Task<Void, Never>?

    func approve(_ list: [ApprovalVm], model: AppModel, label: String = "Approved") {
        for a in list {
            ids.insert(a.id)
            settled[a.id] = Settled(approval: a, word: "Approved")
            tasks[a.id] = Task { [weak self] in
                try? await Task.sleep(for: .seconds(5))
                guard !Task.isCancelled else { return }
                await Self.send(a.id, model: model)
                self?.ids.remove(a.id)
            }
        }
        model.haptic(.success)
        touch()
        let taken = list.map(\.id)
        model.show(label, action: "Undo") { [weak self] in self?.undo(taken) }
    }

    func undo(_ list: [String]) {
        for id in list {
            tasks[id]?.cancel()
            tasks[id] = nil
            ids.remove(id)
            settled[id] = nil
        }
    }

    func denied(_ a: ApprovalVm) {
        settled[a.id] = Settled(approval: a, word: "Denied")
        touch()
    }

    /// Restarts the 5 s after which decided rows collapse.
    func touch() {
        guard !settled.isEmpty else { return }
        collapse?.cancel()
        collapse = Task { [weak self] in
            try? await Task.sleep(for: .seconds(5))
            guard !Task.isCancelled, let self else { return }
            withAnimation(.snappy(duration: 0.3)) { self.settled = [:] }
        }
    }
}

extension Held {
    /// Sends one approval. If the broker refuses or doesn't answer, the row comes back and the toast offers Retry.
    static func send(_ id: String, model: AppModel) async {
        guard let client = model.client else { return }
        do {
            try await client.send(
                .approvalResolve(
                    .with {
                        $0.id = id
                        $0.decision = "allow"
                        $0.scope = "once"
                    }))
        } catch {
            model.failed("Couldn\u{2019}t approve") { Task { await Self.send(id, model: model) } }
        }
    }
}

/// Approve and Deny wherever they show: a production approval asks for Face ID first (unless Account says not to),
/// and a node write always does.
@MainActor
enum Decide {
    static func faceID(_ a: ApprovalVm, model: AppModel) -> Bool {
        a.env == "prod" && (model.settings?.approveProdWith != "hold" || (a.isNode && a.write))
    }

    /// Returns the Face ID error, or nil once approved.
    @discardableResult
    static func approve(_ a: ApprovalVm, model: AppModel) async -> String? {
        if faceID(a, model: model) {
            do {
                try await Passkeys.stepUp(model: model)
            } catch {
                return error.localizedDescription
            }
        }
        Held.shared.approve([a], model: model)
        return nil
    }

    @discardableResult
    static func deny(_ a: ApprovalVm, model: AppModel) async -> Bool {
        guard let client = model.client else { return false }
        do {
            try await client.send(
                .approvalResolve(
                    .with {
                        $0.id = a.id
                        $0.decision = "deny"
                        $0.scope = "once"
                    }))
            model.haptic(.deny)
            Held.shared.denied(a)
            return true
        } catch {
            model.failed("Couldn\u{2019}t deny") { Task { await deny(a, model: model) } }
            return false
        }
    }
}
