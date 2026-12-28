import ClientKit
import SwiftUI
#if os(iOS)
    import UIKit
#endif

@MainActor
@Observable
final class Later {
    static let shared = Later()

    enum Stage: Equatable { case waits, sent }

    private struct Entry {
        let nonce = UUID()
        let words: String
        let model: AppModel
        let send: @MainActor () async throws -> Void
        let refused: (@MainActor () -> Void)?
        var timer: Task<Void, Never>?
    }

    private(set) var stages: [String: Stage] = [:]
    @ObservationIgnored private var entries: [String: Entry] = [:]
    private static let lingers = 10.0

    nonisolated static var seconds: Double {
        #if DEBUG
            if let given = ProcessInfo.processInfo.environment["E2E_UNDO_SECONDS"].flatMap(Double.init) { return given }
        #endif
        return 5
    }

    func isOut(_ id: String) -> Bool { stages[id] != nil }

    func waits(_ id: String) -> Bool { stages[id] == .waits }

    func hold(
        _ id: String, _ words: String, project: String? = nil, model: AppModel, onUndo: (@MainActor () -> Void)? = nil, refused: (@MainActor () -> Void)? = nil,
        send: @escaping @MainActor () async throws -> Void
    ) {
        entries[id]?.timer?.cancel()
        var entry = Entry(words: words, model: model, send: send, refused: refused)
        entry.timer = Task { [weak self] in
            try? await Task.sleep(for: .seconds(Self.seconds))
            if !Task.isCancelled { await self?.go(id) }
        }
        entries[id] = entry
        stages[id] = .waits
        guard !words.isEmpty else { return }
        let same = entries.filter { stages[$0.key] == .waits && $0.value.words == words }.map(\.key)
        model.show(same.count > 1 ? "\(same.count) \(words.lowercased())" : words, action: "Undo", seconds: Self.seconds, project: same.count > 1 ? nil : project) { [weak self] in
            for id in same { self?.undo(id) }
            onUndo?()
        }
    }

    func undo(_ id: String) {
        guard stages[id] == .waits else { return }
        entries[id]?.timer?.cancel()
        entries[id] = nil
        stages[id] = nil
    }

    func drop(_ id: String) {
        entries[id]?.timer?.cancel()
        entries[id] = nil
        stages[id] = nil
    }

    var anyWaits: Bool { stages.values.contains(.waits) }

    func sendAll() async {
        let waiting = stages.filter { $0.value == .waits }.map(\.key)
        guard !waiting.isEmpty else { return }
        #if os(iOS)
            let task = UIApplication.shared.beginBackgroundTask()
            defer { UIApplication.shared.endBackgroundTask(task) }
        #endif
        for id in waiting { await go(id) }
    }

    private func go(_ id: String) async {
        guard let entry = entries[id], stages[id] == .waits else { return }
        stages[id] = .sent
        do {
            try await entry.send()
            entries[id]?.timer = Task { [weak self] in
                try? await Task.sleep(for: .seconds(Self.lingers))
                if !Task.isCancelled, self?.entries[id]?.nonce == entry.nonce { self?.drop(id) }
            }
        } catch {
            if entries[id]?.nonce == entry.nonce { drop(id) }
            entry.refused?()
            if !(error is CancellationError) { entry.model.show(error.localizedDescription) }
        }
    }
}
