import Observation

@MainActor
@Observable
final class Tries {
    private(set) var error = ""
    private(set) var busy = false

    func run(_ send: @escaping @MainActor () async throws -> Void) {
        guard !busy else { return }
        busy = true
        error = ""
        Task {
            do {
                try await send()
            } catch {
                if !error.isCancel { self.error = error.localizedDescription }
            }
            busy = false
        }
    }
}
