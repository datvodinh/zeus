import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

@MainActor
enum Snapshots {
    static func stream(_ machine: String) -> String { "snapshot:\(machine)" }

    static func set(_ machine: String, on: Bool, _ model: AppModel) async {
        let params = Params.machineDecide(
            .with {
                $0.machine = machine
                $0.decision = "update"
                $0.screenSnapshots = on
            })
        if await model.steps(params), !on { forget(machine) }
    }

    static func forget(_ machine: String) {
        #if os(iOS)
            ScreenPictureStore.shared.delete(machine)
        #endif
    }

    static func prune(_ paired: [String]) {
        #if os(iOS)
            ScreenPictureStore.shared.prune(paired: Set(paired))
        #endif
    }

    static func kept(_ machine: String) async -> PlatformImage? {
        #if os(iOS)
            await ScreenPictureStore.shared.picture(machine)
        #else
            nil
        #endif
    }

    static func keep(_ jpeg: Data?, of machine: String, _ facts: SnapshotFacts?) {
        #if os(iOS)
            if PictureRules.dropCopy(facts) {
                forget(machine)
            } else if let jpeg, let facts {
                ScreenPictureStore.shared.ingest(machine, jpeg: jpeg, takenMs: facts.stillMs)
            }
        #endif
    }
}

struct PictureItem: View {
    let m: MachineVm
    let state: String?
    let model: AppModel
    @Binding var asking: Bool

    var body: some View {
        if state == "on" || state == "off" {
            Button(state == "on" ? "Turn Off Screen Picture" : "Turn On Screen Picture") {
                if state == "off", !Kit.pointer { asking = true } else { Task { await Snapshots.set(m.id, on: state == "off", model) } }
            }
            .accessibilityIdentifier("machine-pictures")
        }
    }
}

struct PictureAsk: ViewModifier {
    @Environment(AppModel.self) private var model
    let m: MachineVm
    @Binding var asking: Bool

    func body(content: Content) -> some View {
        content.sheet(isPresented: $asking) {
            ConfirmSheet(
                ask: ScreenCard.title(owner: ScreenCard.owner(m.os)), words: ScreenCard.keptLine(device: Kit.wide ? "iPad" : "iPhone"),
                act: "Turn On", id: "screen-ask", actId: "screen-turn-on"
            ) {
                Task { await Snapshots.set(m.id, on: true, model) }
            }
        }
    }
}
