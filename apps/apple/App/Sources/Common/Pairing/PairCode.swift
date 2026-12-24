import AppRules
import ClientKit
import CoreFFI
import Observation
import SwiftUI

enum PairSystem: String, CaseIterable {
    case mac = "Mac"
    case linux = "Linux"
    case windows = "Windows"
}

@MainActor
@Observable
final class PairCode {
    var system = PairSystem.mac
    private(set) var error = ""
    private(set) var copied = false
    private(set) var expired = false
    private var now = Fmt.nowMs()
    private var setup: Protocol_V1_SetupCode?
    private var madeMs: Int64 = 0
    private var wanted = true
    private static let life: Int64 = 600_000

    var id: String { setup?.id ?? "" }
    var isUntracked: Bool { setup.map { $0.id.isEmpty } ?? false }
    var command: String { setup.map { system == .windows ? $0.windowsCommand : $0.command } ?? "" }
    var quietMs: Int64 { madeMs > 0 ? max(0, now - madeMs) : 0 }
    var minutesLeft: Int { expiresMs > 0 ? max(0, Int((expiresMs - max(now, madeMs) + 59_999) / 60_000)) : 0 }

    private var expiresMs: Int64 {
        guard let setup, madeMs > 0 else { return 0 }
        let left = setup.expiresMs - madeMs
        return madeMs + (left > 0 && left <= Self.life ? left : Self.life)
    }

    func progress(_ fleet: FleetView) -> SetupCodeVm? { id.isEmpty ? nil : fleet.setupCodes.first { $0.id == id } }

    func renew() {
        wanted = true
        expired = false
    }

    func keep(_ client: Client) async {
        while !Task.isCancelled {
            let time = Fmt.nowMs()
            if time - now >= 5000 { now = time }
            let p = progress(client.fleet())
            let ranOut = (expiresMs > 0 && expiresMs <= time) || p?.failure == "code_expired"
            if setup != nil, !wanted, ranOut, !PairStage.started(state: p?.state ?? "", failure: p?.failure ?? "") {
                wanted = true
                expired = true
            }
            if wanted { await make(client) }
            try? await Task.sleep(for: .seconds(error.isEmpty ? 1 : 5))
        }
    }

    func copy(_ model: AppModel) {
        Clipboard.copy(command)
        model.haptic(.success)
        expired = false
        copied = true
        Task {
            try? await Task.sleep(for: .seconds(1.5))
            copied = false
        }
    }

    private func make(_ client: Client) async {
        do {
            setup = try await client.call(.setupCodeCreate(.with { $0.role = "computer" }), { if case .setupCode(let x) = $0 { x } else { nil } })
            madeMs = Fmt.nowMs()
            now = madeMs
            wanted = false
            error = ""
        } catch {
            if !Task.isCancelled { self.error = error.localizedDescription }
        }
    }
}
