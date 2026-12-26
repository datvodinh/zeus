import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AddMachineSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @State private var pair = PairCode()
    @State private var approve = Approve()
    @State private var about = ""

    var body: some View {
        let at = Pairing(pair, fleet: client.fleet())
        let asks = at.machine != nil
        let inside = asks && approve.agents
        SheetPage(
            inside ? "Agents" : at.machine?.name ?? "Add a Machine", width: asks ? 380 : 460,
            back: inside ? { withAnimation(.settle) { approve.agents = false } } : nil,
            closes: Kit.wide ? !asks && !at.stage.isGoing : at.stage != .online,
            aside: Kit.wide && at.waits ? AnyView(PairStatus(stage: at.stage)) : nil
        ) {
            if asks {
                ApproveGroups(approve: approve) {
                    InputRow(label: "For", text: $about, prompt: "What it does for you", id: "add-machine-description")
                }
                Refused(approve.error)
            } else {
                PairStep(pair: pair, at: at)
                Refused(pair.error)
            }
        } foot: {
            foot(at, asks: asks)
        }
        .animation(.settle, value: at.stage)
        .region("add-machine-sheet")
        .onChange(of: at.machine, initial: true) { _, machine in approve.ask(about: machine) }
        .task { await pair.keep(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    @ViewBuilder private func foot(_ at: Pairing, asks: Bool) -> some View {
        if asks {
            ApproveButtons(approve: approve) { machine in
                describe(machine)
                if pair.isUntracked { dismiss() }
            }
        } else if at.stage == .failed {
            Button("New Command") { pair.renew() }.buttonStyle(.main.wide).accessibilityIdentifier("new-command")
        } else if at.stage.isGoing {
            Button("Done") { dismiss() }
                .buttonStyle(at.stage == .online ? .main.wide : .quiet.wide)
                .accessibilityIdentifier("pair-done")
        } else {
            if !Kit.wide { PairStatus(stage: at.stage) }
            CopyCommand(pair: pair)
        }
    }

    private func describe(_ machine: String) {
        let words = String(about.trimmingCharacters(in: .whitespacesAndNewlines).prefix(500))
        guard !words.isEmpty else { return }
        let params = Params.machineDecide(
            .with {
                $0.machine = machine
                $0.decision = "update"
                $0.description_p = words
            })
        Task { _ = try? await client.send(params) }
    }
}
