import AppRules
import ClientKit
import SwiftUI

typealias Connection = Protocol_V1_CredentialInfo

extension Connection {
    var later: String { "connection:\(name)" }
    var threads: [Protocol_V1_ConnectionUse] { allowed.filter { !$0.thread.isEmpty } }
    var schedules: [Protocol_V1_ConnectionUse] { allowed.filter { !$0.schedule.isEmpty } }
    func has(_ words: String) -> Bool { "\(name)\n\(description_p)".localizedCaseInsensitiveContains(words) }
    var places: String { ConnectionWords.allowed(threads: threads.count, schedules: schedules.count) }
}

extension Kept<[Connection]> {
    var connections: [Connection]? {
        now?.filter { $0.kind == "connection" && !Later.shared.isOut($0.later) }.sorted { $0.name.localizedCompare($1.name) == .orderedAscending }
    }
}

extension Protocol_V1_CredentialSet {
    init(_ c: Connection, values: [ConnectionForm.Value]) {
        self.init()
        kind = c.kind
        name = c.name
        provider = c.provider
        description_p = c.description_p
        hosts = c.hosts
        machines = c.machines
        self.values = values.map { value in
            .with {
                $0.key = value.key
                $0.value = value.value
            }
        }
    }
}

extension AppModel {
    func save(_ c: Connection, values: [ConnectionForm.Value] = [], _ change: (inout Connection) -> Void = { _ in }) async throws {
        guard let client else { return }
        var next = c
        change(&next)
        let list = (Stores.credentials.now ?? []).map { $0.kind == c.kind && $0.name == c.name ? next : $0 }
        let params = Params.credentialSet(Protocol_V1_CredentialSet(next, values: values))
        try await Stores.credentials.change(client, to: list) { _ = try await client.send(params) }
    }

    func put(_ c: Connection, _ change: (inout Connection) -> Void) {
        var next = c
        change(&next)
        Task { [next] in
            do { try await save(c) { $0 = next } } catch { show(error.localizedDescription) }
        }
    }

    func remove(_ c: Connection) {
        guard let client else { return }
        let params = Params.credentialRevoke(
            .with {
                $0.kind = c.kind
                $0.name = c.name
                $0.delete = true
            })
        Later.shared.hold(c.later, "Deleted", model: self) {
            _ = try await client.send(params)
            await Stores.credentials.load(client)
        }
    }

    func take(_ c: Connection, from thread: String) async {
        await run(
            .credentialDisallow(
                .with {
                    $0.name = c.name
                    $0.thread = thread
                }))
        if let client { await Stores.credentials.load(client) }
    }
}
