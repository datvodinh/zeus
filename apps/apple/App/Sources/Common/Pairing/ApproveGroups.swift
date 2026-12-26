import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ApproveGroups<More: View>: View {
    @Bindable var approve: Approve
    @ViewBuilder var more: More

    var body: some View {
        if let m = approve.machine {
            if approve.agents {
                agents.transition(.part(deeper: true))
            } else {
                VStack(spacing: Kit.now.gap) {
                    SheetQuestion(m.fingerprint.isEmpty ? "Add \(m.name)?" : "Does it show this code?")
                    if !m.fingerprint.isEmpty { BigCode(code: m.fingerprint, roomy: true, id: "machine-fingerprint") }
                    Rows {
                        if !m.system.isEmpty { Cell("System", value: m.system) }
                        ToggleCell("Runs threads", isOn: $approve.threads, id: "approve-runs-threads")
                        if approve.threads {
                            Cell("Agents", value: Fmt.share(approve.on.count, of: approve.offered.count), chevron: true) {
                                withAnimation(.settle) { approve.agents = true }
                            }
                            .accessibilityIdentifier("approve-agents")
                        }
                        more
                    }
                }
                .region("approve-machine")
            }
        }
    }

    private var agents: some View {
        Rows {
            ForEach(approve.offered, id: \.self) { h in
                AgentRow(harness: h) {
                    Switch(isOn: approve.allows(h)).accessibilityLabel(Fmt.harness(h)).accessibilityIdentifier("approve-\(h)")
                }
            }
        }
        .region("approve-agents-page")
    }
}

extension ApproveGroups where More == EmptyView {
    init(approve: Approve) {
        self.init(approve: approve) { EmptyView() }
    }
}

struct ApproveButtons: View {
    @Environment(AppModel.self) private var model
    let approve: Approve
    var approved: (String) -> Void = { _ in }

    var body: some View {
        HStack(spacing: 8) {
            Button("No") { approve.decide(false, model) }.buttonStyle(.quiet.wide).accessibilityIdentifier("reject")
            Button("Yes, Add It") { approve.decide(true, model, approved: approved) }
                .buttonStyle(.main.wide)
                .accessibilityIdentifier("approve-add")
        }
        .disabled(approve.busy)
    }
}
