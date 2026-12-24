import ClientKit
import SwiftUI

@MainActor
@Observable
final class Kept<Value: Equatable & Sendable> {
    private(set) var now: Value?
    @ObservationIgnored private weak var owner: Client?
    @ObservationIgnored private var sent: Task<Void, any Error>?
    @ObservationIgnored private let read: @MainActor (Client) async throws -> Value

    init(_ read: @escaping @MainActor (Client) async throws -> Value) {
        self.read = read
    }

    func load(_ client: Client) async {
        own(client)
        let shown = now
        guard let next = try? await read(client), owner === client, now == shown else { return }
        now = next
    }

    func change(_ client: Client, to next: Value, send: @escaping @MainActor () async throws -> Void) async throws {
        own(client)
        let before = now
        let last = sent
        now = next
        let task = Task {
            _ = await last?.result
            try await send()
        }
        sent = task
        do {
            try await task.value
        } catch {
            if now == next { now = before }
            await load(client)
            throw error
        }
        if now == next { await load(client) }
    }

    func take(_ next: Value, from client: Client) {
        own(client)
        now = next
    }

    private func own(_ client: Client) {
        guard owner !== client else { return }
        owner = client
        now = nil
        sent = nil
    }
}

@MainActor
enum Stores {
    static let agents = Kept { client in
        try await client.call(.agentList(.init())) { if case .agents(let x) = $0 { x.agents } else { nil } }
    }

    static let credentials = Kept { client in
        try await client.call(.credentialList(.init())) { if case .credentials(let x) = $0 { x.credentials } else { nil } }
    }

    static let backups = Kept { client in
        try await client.call(.backupList(.init())) { if case .backups(let x) = $0 { x } else { nil } }
    }

    static let rules = Kept { client in
        try await client.call(.ruleList(.init())) { if case .rules(let x) = $0 { x.rules } else { nil } }
    }
}

extension View {
    func keeps<Value>(_ kept: Kept<Value>) -> some View { modifier(LoadsKept(kept: kept)) }
}

private struct LoadsKept<Value: Equatable & Sendable>: ViewModifier {
    @Environment(Client.self) private var client
    let kept: Kept<Value>

    func body(content: Content) -> some View {
        content.task { await kept.load(client) }
    }
}
