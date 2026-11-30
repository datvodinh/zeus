import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The agents a computer offers, each with its switch.
struct ApproveAgents: View {
    let machine: MachineVm
    let draft: ApproveDraft

    var body: some View {
        Group2 {
            ForEach(Array(ApproveDraft.offered(machine).enumerated()), id: \.element) { i, h in
                if i > 0 { Sep() }
                ToggleCell(label: Fmt.harness(h), isOn: draft.agent(h), id: "agent-\(h)")
            }
        }
        .region("approve-agents-page")
    }
}
