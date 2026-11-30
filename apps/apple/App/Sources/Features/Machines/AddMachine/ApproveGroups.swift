import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A computer that asks to join (component 52): its name and system, its environment, and one row for its agents.
struct ApproveGroups: View {
    let machine: MachineVm
    @Bindable var draft: ApproveDraft
    let agents: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: Theme.S.section) {
            Group2 {
                VStack(alignment: .leading, spacing: 2) {
                    Text(machine.name).font(.scaled(size: 19, weight: .semibold)).foregroundStyle(Theme.text)
                    Text([Fmt.system(machine.os), machine.arch].filter { !$0.isEmpty }.joined(separator: " · "))
                        .font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                }
                .lineLimit(1)
                .padding(.horizontal, Theme.S.cell)
                .padding(.vertical, 8)
                .frame(maxWidth: .infinity, minHeight: CGFloat(66).grown, alignment: .leading)
                Sep()
                ToggleCell(label: "Runs Threads", isOn: $draft.runsThreads, id: "approve-runs-threads")
            }
            // A computer that runs coordinators only has no environment or agents to choose.
            Group {
                VStack(alignment: .leading, spacing: 0) {
                    Header(text: "Environment")
                    FormSegments(
                        id: "approve-env", options: [("dev", "Dev"), ("staging", "Staging"), ("prod", "Prod")],
                        selection: $draft.env)
                }
                Group2 {
                    Cell("Agents", action: agents) { ApproveCount(on: chosen, of: offered.count) }
                        .accessibilityIdentifier("approve-agents")
                }
            }
            .opacity(draft.runsThreads ? 1 : 0.4)
            .disabled(!draft.runsThreads)
        }
        .region("approve-machine")
    }

    private var offered: [String] { ApproveDraft.offered(machine) }
    private var chosen: Int { offered.filter { draft.on.contains($0) }.count }
}
