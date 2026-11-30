import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Add a Machine (component 52): the sign-in sheet's shape, 548 tall at both steps. The command, then the computer
/// that asks to join; the buttons belong to the sheet and never scroll.
struct AddMachineSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @State private var known: Set<String>?
    @State private var pair = PairCode()
    @State private var draft: ApproveDraft?
    @State private var agents = false

    var body: some View {
        let fleet = client.fleet()
        let fresh = fleet.machines.first { m in m.status == "pending" || !(known?.contains(m.id) ?? true) }
        let waiting = draft?.approved == true ? fleet.machines.first { $0.id == draft?.id } : fresh?.status == "pending" ? fresh : nil
        VStack(spacing: 0) {
            AddMachineHeader(agents: $agents) { dismiss() }
            ScrollView {
                Group {
                    if let waiting, let draft {
                        ApprovePages(machine: waiting, draft: draft, agents: $agents).transition(.opacity)
                    } else {
                        PairCommand(pair: pair).transition(.opacity)
                    }
                }
                .padding(.top, 8)
                .padding(.bottom, 12)
                .frame(maxWidth: .infinity, alignment: .top)
            }
            .scrollBounceBehavior(.basedOnSize)
            .safeAreaBar(edge: .bottom, spacing: 0) { bar(waiting) }
            .animation(.easeInOut(duration: 0.2), value: draft == nil)
        }
        .padding(.top, 10)
        .padding(.horizontal, Theme.S.edge)
        .ignoresSafeArea(.container, edges: .bottom)
        .environment(\.groupFill, Color.white.opacity(0.07))
        .environment(\.inSheet, true)
        .addMachineSize()
        .region("add-machine-sheet")
        .onAppear { known = Set(fleet.machines.map(\.id)) }
        .onChange(of: waiting?.id, initial: true) {
            agents = false
            draft = waiting.map { ApproveDraft($0) }
        }
        .onChange(of: fresh?.status) { _, s in
            guard s == "approved" else { return }
            if draft?.approved != true { model.haptic(.success) }
            dismiss()
        }
        .task { await pair.keep(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    @ViewBuilder private func bar(_ waiting: MachineVm?) -> some View {
        VStack(spacing: 12) {
            if let waiting, let draft {
                PairStatus(error: draft.error)
                ApproveButtons(machine: waiting, draft: draft) { dismiss() }
            } else {
                PairStatus(waiting: true, error: pair.error)
                CopyCommandButton(pair: pair)
            }
        }
        .padding(.top, 8)
        .padding(.bottom, 30)
        .animation(.easeInOut(duration: 0.2), value: draft == nil)
    }
}

extension View {
    /// 548 tall on iPhone and iPad; on the Mac 468 wide and the same height at the Mac's 0.9.
    fileprivate func addMachineSize() -> some View {
        #if os(macOS)
        frame(width: 468, height: CGFloat(548).kit).presentationBackground(.regularMaterial)
        #else
        presentationDetents([.height(548)]).presentationDragIndicator(.visible).presentationBackground(.regularMaterial)
        #endif
    }
}
