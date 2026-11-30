import ClientKit
import CoreFFI
import Observation
import SwiftUI

/// The command that pairs a computer: which system it is for, its code (renewed when it runs out), and Copy.
@MainActor @Observable
final class PairCode {
    var system = "mac"
    var error = ""
    private(set) var copied = false
    private var setup: Protocol_V1_SetupCode?

    var code: String { setup?.code ?? "" }
    var command: String { setup.map { system == "windows" ? $0.windowsCommand : $0.command } ?? "" }

    func keep(_ client: Client) async {
        while !Task.isCancelled {
            if setup == nil || (setup?.expiresMs ?? 0) < Fmt.nowMs() {
                do {
                    setup = try await client.call(
                        .setupCodeCreate(
                            .with {
                                $0.role = "computer"
                                $0.env = "dev"
                            }),
                        { if case .setupCode(let x) = $0 { x } else { nil } })
                    error = ""
                } catch {
                    if !Task.isCancelled { self.error = error.localizedDescription }
                }
            }
            try? await Task.sleep(for: .seconds(15))
        }
    }

    func copy(_ model: AppModel) {
        Clipboard.copy(command)
        model.haptic(.success)
        copied = true
        Task {
            try? await Task.sleep(for: .seconds(1.5))
            copied = false
        }
    }
}
