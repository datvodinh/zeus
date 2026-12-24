import CoreFFI
import DesignSystem
import SwiftUI

struct WaitingPage: View {
    let m: MachineVm
    @State private var approve = Approve()

    var body: some View {
        let inside = approve.agents
        Page {
            ApproveGroups(approve: approve)
            Refused(approve.error)
        }
        .foot { ApproveButtons(approve: approve) }
        .bar(BarName(name: inside ? "Agents" : m.name, plain: inside, back: inside ? { withAnimation(.settle) { approve.agents = false } } : nil)) {
            Text(inside ? m.name : "Wants to join")
        }
        .onChange(of: Joining(m), initial: true) { _, machine in approve.ask(about: machine) }
        .region("machine-waiting")
    }
}
