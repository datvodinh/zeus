import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Pair a Computer: the command, then the computer that asks to join, with one row of buttons pinned at every step.
struct PairScreen: View {
    @Environment(Client.self) private var client
    let back: () -> Void
    let next: () -> Void
    @State private var pair = PairCode()
    @State private var draft: ApproveDraft?
    @State private var agents = false

    var body: some View {
        let fleet = client.fleet()
        let approved = fleet.machines.filter { $0.status == "approved" }
        let waiting = fleet.machines.first { $0.status == "pending" }
        let done = waiting == nil && !approved.isEmpty
        OnboardingPage(title: agents ? "Agents" : "Pair a Computer", id: "pair", back: agents ? { agents = false } : back,
                       skip: "Skip", onSkip: agents || done ? nil : next, plainSkip: true, inline: true, pinned: true) {
            if !approved.isEmpty, !agents { PairedComputers(machines: approved) }
            Group {
                if let waiting, let draft {
                    ApprovePages(machine: waiting, draft: draft, agents: $agents).transition(.opacity)
                } else {
                    PairCommand(pair: pair).transition(.opacity)
                }
            }
            .animation(.easeInOut(duration: 0.2), value: draft == nil)
        } foot: {
            if let waiting, let draft {
                if !draft.error.isEmpty { PairStatus(error: draft.error) }
                ApproveButtons(machine: waiting, draft: draft)
            } else if done {
                if !pair.error.isEmpty { PairStatus(error: pair.error) }
                Button("Continue", action: next)
                    .buttonStyle(.pillPrimaryLarge)
                    .accessibilityIdentifier("continue")
            } else {
                PairStatus(waiting: true, error: pair.error)
                CopyCommandButton(pair: pair)
            }
        }
        .onChange(of: waiting?.id, initial: true) {
            agents = false
            draft = waiting.map { ApproveDraft($0) }
        }
        .task { await pair.keep(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}
