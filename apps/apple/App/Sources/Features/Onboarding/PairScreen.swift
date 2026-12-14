import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Pair a Computer: the command, then each step of its pairing as the broker reports it, with one row of buttons
/// pinned at every step.
struct PairScreen: View {
    @Environment(Client.self) private var client
    let back: () -> Void
    let next: () -> Void
    /// Skip leaves onboarding for the app, where Getting started keeps the steps left.
    let skip: () -> Void
    @State private var pair = PairCode()
    @State private var draft: ApproveDraft?
    @State private var agents = false
    @State private var now = Fmt.nowMs()

    var body: some View {
        let fleet = client.fleet()
        let approved = fleet.machines.filter { $0.status == "approved" }
        let p = pair.progress(fleet)
        // A broker before v1.62 says nothing about the code: any computer that waits is the one to approve.
        let legacy = pair.id.isEmpty
        let pending = fleet.machines.first(where: { $0.status == "pending" })
        let stage: PairStage =
            legacy
            ? (pending != nil ? .approve : .waiting)
            : PairStage(p, quietMs: pair.madeMs == 0 ? 0 : now - pair.madeMs)
        let joined = fleet.machines.first(where: { $0.id == p?.machine })
        let waiting = stage != .approve ? nil : legacy ? pending : joined
        let busy = stage == .joining || stage == .failed || waiting != nil
        let done = !busy && (!approved.isEmpty || stage == .approved || stage == .online)
        OnboardingPage(
            title: agents ? "Agents" : "Pair a Computer", id: "pair", back: agents ? { agents = false } : back,
            skip: "Skip", onSkip: agents || done ? nil : skip, plainSkip: true, inline: true, pinned: true
        ) {
            if !approved.isEmpty, !agents { PairedComputers(machines: approved) }
            Group {
                if let waiting, let draft {
                    ApprovePages(machine: waiting, draft: draft, agents: $agents).transition(.opacity)
                } else if stage == .failed, let p {
                    PairFailed(p: p).transition(.opacity)
                } else if let p, stage == .joining || (done && (stage == .approved || stage == .online)) {
                    PairSteps(p: p, stage: stage, fingerprint: joined?.fingerprint ?? "").transition(.opacity)
                } else if !done {
                    VStack(spacing: 12) {
                        PairCommand(pair: pair)
                        PairNotes(pair: pair, stage: stage, now: now)
                    }
                    .transition(.opacity)
                }
            }
            .animation(.easeInOut(duration: 0.2), value: stage)
        } foot: {
            MacStepNav(back: agents ? { agents = false } : back, skip: agents || done ? nil : skip)
            if let waiting, let draft {
                if !draft.error.isEmpty { PairStatus(error: draft.error) }
                ApproveButtons(machine: waiting, draft: draft)
            } else if done {
                Button("Continue", action: next)
                    .buttonStyle(.pillPrimaryLarge)
                    .accessibilityIdentifier("continue")
            } else if stage == .failed {
                Button("New Command") { pair.renew() }
                    .buttonStyle(.pillPrimaryLarge)
                    .accessibilityIdentifier("new-command")
            } else if stage == .joining {
                PairStatus()
            } else {
                PairStatus(waiting: true, error: pair.error, text: stage == .noContact ? "Nothing has reached the broker yet" : nil)
                CopyCommandButton(pair: pair)
            }
        }
        .onChange(of: waiting?.id, initial: true) {
            agents = false
            draft = waiting.map { ApproveDraft($0) }
        }
        .task { await pair.keep(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(5))
                now = Fmt.nowMs()
            }
        }
    }
}
