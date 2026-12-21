import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Add a Machine (component 52): the sign-in sheet's shape, 548 tall at every step. The command, then each step of
/// the computer's pairing as the broker reports it on the code; the buttons belong to the sheet and never scroll.
struct AddMachineSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @State private var known: Set<String>?
    @State private var pair = PairCode()
    @State private var draft: ApproveDraft?
    @State private var agents = false
    @State private var now = Fmt.nowMs()

    var body: some View {
        let fleet = client.fleet()
        let p = pair.progress(fleet)
        // A broker before v1.62 says nothing about the code: the computer that newly waits is the one to approve.
        let legacy = pair.id.isEmpty
        let fresh = fleet.machines.first { m in m.status == "pending" || !(known?.contains(m.id) ?? true) }
        let stage: PairStage =
            legacy
            ? (fresh?.status == "pending" || draft?.approved == true ? .approve : .waiting)
            : PairStage(p, quietMs: pair.madeMs == 0 ? 0 : now - pair.madeMs)
        let waiting = asking(fleet, stage: stage, machine: legacy ? nil : p?.machine, fresh: fresh)
        VStack(spacing: 0) {
            AddMachineHeader(agents: $agents) { dismiss() }
            PinnedBar {
                Group {
                    if let waiting, let draft {
                        ApprovePages(machine: waiting, draft: draft, agents: $agents).transition(.opacity)
                    } else if stage == .failed, let p {
                        PairFailed(p: p).transition(.opacity)
                    } else if let p, [.joining, .approved, .online].contains(stage) {
                        PairSteps(p: p, stage: stage, fingerprint: fleet.machines.first { $0.id == p.machine }?.fingerprint ?? "")
                            .transition(.opacity)
                    } else {
                        VStack(spacing: 12) {
                            PairCommand(pair: pair)
                            PairNotes(pair: pair, stage: stage, now: now)
                        }
                        .transition(.opacity)
                    }
                }
                .padding(.top, 8)
            } bar: {
                bar(waiting, stage: stage, failure: p?.failure ?? "", name: p?.machineName ?? "")
            }
            .animation(.fade, value: stage)
        }
        .padding(.top, 10)
        .padding(.horizontal, Theme.S.edge)
        .ignoresSafeArea(.container, edges: .bottom)
        .environment(\.groupFill, Theme.overlay(0.07))
        .environment(\.inSheet, true)
        .addMachineSize()
        .region("add-machine-sheet")
        .onAppear { known = Set(fleet.machines.map(\.id)) }
        .onChange(of: waiting?.id, initial: true) {
            agents = false
            draft = waiting.map { ApproveDraft($0) }
        }
        .onChange(of: fresh?.status) { _, s in
            guard legacy, s == "approved" else { return }
            if draft?.approved != true { model.haptic(.success) }
            dismiss()
        }
        .onChange(of: stage) { _, s in
            if s == .online { model.haptic(.success) }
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

    /// The computer to approve: the one that joined with this code, or on an older broker the one that newly waits.
    private func asking(_ fleet: FleetView, stage: PairStage, machine: String?, fresh: MachineVm?) -> MachineVm? {
        guard stage == .approve else { return nil }
        if let machine { return fleet.machines.first(where: { $0.id == machine }) }
        if draft?.approved == true { return fleet.machines.first(where: { $0.id == draft?.id }) }
        return fresh
    }

    /// The Mac's way out of the dialog, in place of the sheet's close: Cancel before the main button. Escape presses it.
    @ViewBuilder private var cancel: some View {
        if DeskLook.pointer {
            Button("Cancel") { dismiss() }
                .buttonStyle(.pillLarge)
                .keyboardShortcut(.cancelAction)
                .accessibilityIdentifier("add-machine-close")
        }
    }

    /// The Mac's dialog has its buttons in one row at the trailing edge, Cancel first, with the status leading.
    @ViewBuilder private func bar(_ waiting: MachineVm?, stage: PairStage, failure: String, name: String) -> some View {
        let mac = DeskLook.pointer
        let rows = mac ? AnyLayout(HStackLayout(spacing: 8)) : AnyLayout(VStackLayout(spacing: 12))
        rows {
            if let waiting, let draft {
                PairStatus(error: draft.error)
                cancel
                ApproveButtons(machine: waiting, draft: draft, dialog: DeskLook.pointer) { if pair.id.isEmpty { dismiss() } }
            } else if stage == .failed {
                if mac { Spacer(minLength: 0) }
                cancel
                Theme.pair {
                    if pairFailure(failure, name).done {
                        Button("Done") { dismiss() }.buttonStyle(.pillLarge).accessibilityIdentifier("pair-done")
                    }
                    Button("New Command") { pair.renew() }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("new-command")
                }
            } else if [.joining, .approved, .online].contains(stage) {
                PairStatus()
                Button("Done") { dismiss() }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("pair-done")
            } else {
                PairStatus(waiting: true, error: pair.error, text: stage == .noContact ? "Nothing has reached the broker yet" : nil)
                cancel
                CopyCommandButton(pair: pair)
            }
        }
        .padding(.bottom, mac ? 16 : 30)
        .animation(.fade, value: draft == nil)
    }
}

extension View {
    /// 548 tall on iPhone and iPad, and a button's row taller where Reject and Approve and Add stack; on the Mac 468 wide and the same height at the Mac's 0.9.
    fileprivate func addMachineSize() -> some View {
        #if os(macOS)
            frame(width: 468, height: CGFloat(548).kit).presentationBackground(.regularMaterial)
        #else
            presentationDetents([.height(TextScale.shared.roomy ? 548 + CGFloat(50).grown + 10 : 548)]).presentationDragIndicator(.visible).presentationBackground(.regularMaterial)
        #endif
    }
}
