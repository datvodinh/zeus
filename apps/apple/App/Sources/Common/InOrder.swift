import Foundation

@MainActor
final class InOrder {
    private var last: Task<Bool, Never>?

    func run(_ work: @escaping @MainActor () async -> Bool) async -> Bool {
        let before = last
        let task = Task {
            _ = await before?.value
            return await work()
        }
        last = task
        return await task.value
    }
}
