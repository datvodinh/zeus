import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The computer's groups with its agents pushed over them, inside one sheet or one page.
struct ApprovePages: View {
    let machine: MachineVm
    let draft: ApproveDraft
    @Binding var agents: Bool

    var body: some View {
        ZStack(alignment: .top) {
            if agents {
                ApproveAgents(machine: machine, draft: draft)
                    .transition(.move(edge: .trailing).combined(with: .opacity))
            } else {
                ApproveGroups(machine: machine, draft: draft) { agents = true }
                    .transition(.move(edge: .leading).combined(with: .opacity))
            }
        }
        .animation(.snappy(duration: 0.3), value: agents)
    }
}
