import ClientKit
import CoreFFI
import Observation
import SwiftUI

/// The command that pairs a computer: which system it is for, its code, how its pairing goes, and Copy. The code is
/// replaced only when you ask, or when it ran out before a computer used it, and then `expired` says the command
/// copied before no longer works (guided-onboarding D6).
@MainActor @Observable
final class PairCode {
    var system = "mac"
    var error = ""
    private(set) var copied = false
    private(set) var expired = false
    private(set) var madeMs: Int64 = 0
    private var setup: Protocol_V1_SetupCode?
    private var wanted = true

    var code: String { setup?.code ?? "" }
    var id: String { setup?.id ?? "" }
    // Counted on this device's clock from when the code came, so a clock that differs from the broker's still gets
    // ten minutes; the broker's code_expired ends it either way.
    var expiresMs: Int64 {
        guard let setup, madeMs > 0 else { return 0 }
        let left = setup.expiresMs - madeMs
        return madeMs + (left > 0 && left <= 600_000 ? left : 600_000)
    }
    var command: String { setup.map { system == "windows" ? $0.windowsCommand : $0.command } ?? "" }

    /// The broker's word on this code's pairing; nil from a broker before v1.62.
    func progress(_ fleet: FleetView) -> SetupCodeVm? {
        id.isEmpty ? nil : fleet.setupCodes.first { $0.id == id }
    }

    func minutesLeft(now: Int64) -> Int {
        guard expiresMs > 0 else { return 0 }
        return max(0, Int(((expiresMs - max(now, madeMs)) + 59_999) / 60_000))
    }

    /// New Command: a new code, nothing marked expired.
    func renew() {
        wanted = true
        expired = false
    }

    func keep(_ client: Client) async {
        while !Task.isCancelled {
            let p = progress(client.fleet())
            let started = PairStage.started(p)
            let ranOut = (expiresMs > 0 && expiresMs <= Fmt.nowMs()) || p?.failure == "code_expired"
            if setup != nil, ranOut, !started, !wanted {
                wanted = true
                expired = true
            }
            if wanted {
                do {
                    setup = try await client.call(
                        .setupCodeCreate(
                            .with {
                                $0.role = "computer"
                            }),
                        { if case .setupCode(let x) = $0 { x } else { nil } })
                    madeMs = Fmt.nowMs()
                    wanted = false
                    error = ""
                } catch {
                    if !Task.isCancelled { self.error = error.localizedDescription }
                }
            }
            try? await Task.sleep(for: .seconds(1))
        }
    }

    func copy(_ model: AppModel) {
        Clipboard.copy(command)
        model.haptic(.success)
        copied = true
        expired = false
        Task {
            try? await Task.sleep(for: .seconds(1.5))
            copied = false
        }
    }
}
