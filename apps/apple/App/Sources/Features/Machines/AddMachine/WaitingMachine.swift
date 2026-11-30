import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A waiting computer's own page: its groups, with Reject and Approve and Add pinned over the tab bar.
struct WaitingMachine: View {
    let machine: MachineVm
    @State private var draft: ApproveDraft
    @State private var agents = false

    init(machine: MachineVm) {
        self.machine = machine
        _draft = State(initialValue: ApproveDraft(machine))
    }

    var body: some View {
        page { ApproveGroups(machine: machine, draft: draft) { agents = true } }
            .navigationDestination(isPresented: $agents) {
                page { ApproveAgents(machine: machine, draft: draft) }
                    .screen()
                    .navigationTitle("Agents")
                    .inlineTitle()
                    .modifier(TabBarShown())
            }
            .onChange(of: draft.approved) { agents = false }
    }

    private func page<C: View>(@ViewBuilder _ content: () -> C) -> some View {
        ScrollView {
            content()
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 8)
                .frame(maxWidth: 720)
                .frame(maxWidth: .infinity)
        }
        .scrollBounceBehavior(.basedOnSize)
        .safeAreaBar(edge: .bottom, spacing: 0) {
            VStack(spacing: 12) {
                if !draft.error.isEmpty { PairStatus(error: draft.error) }
                ApproveButtons(machine: machine, draft: draft)
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 8)
            .padding(.bottom, 12)
            .frame(maxWidth: 720)
        }
    }
}
