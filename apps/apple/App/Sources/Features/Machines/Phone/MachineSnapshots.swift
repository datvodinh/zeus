#if os(iOS)
    import ClientKit
    import CoreFFI
    import SwiftUI

    /// Pictures of a computer's own screen on the phone: switching them, watching for them and keeping the newest.
    @MainActor
    enum MachineSnapshots {
        static func desktop(_ machine: String) -> String { "snapshot:\(machine)" }

        /// Turning pictures on confirms with your passkey (Face ID with the device key); off never asks.
        @discardableResult
        static func set(_ machine: String, on: Bool, model: AppModel) async -> Bool {
            let done =
                await RealScreen.stepped(
                    .machineDecide(
                        .with {
                            $0.machine = machine
                            $0.decision = "update"
                            $0.screenSnapshots = on
                        }), model: model) != nil
            if done, !on { ScreenPictureStore.shared.delete(machine) }
            return done
        }

        /// Follows the row: a copy goes the moment pictures are off, and the newest picture the broker has is kept.
        static func reconcile(_ machine: String, client: Client) {
            let store = ScreenPictureStore.shared
            guard let facts = PhoneMachines.facts(client, machine) else { return }
            if PictureRules.dropCopy(facts) {
                store.delete(machine)
            } else if let last = client.lastDesktopFrame(desktop(machine)) {
                store.ingest(machine, jpeg: last.jpeg, takenMs: facts.stillMs)
            }
        }

        /// Watches the thumbnails while the calling task runs.
        static func keep(_ machine: String, client: Client) async {
            for await f in client.desktopFrames(desktop(machine), thumb: true) {
                guard let facts = PhoneMachines.facts(client, machine), !PictureRules.dropCopy(facts) else { continue }
                ScreenPictureStore.shared.ingest(machine, jpeg: f.jpeg, takenMs: facts.stillMs)
            }
        }
    }
#endif
