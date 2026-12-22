import ClientKit
import DesignSystem
import SwiftUI

/// The two pages of the Machines tab on iPhone.
enum MachinesPage: String, CaseIterable {
    case machines = "Machines"
    case agents = "Agents"
}

#if os(iOS)
    /// The Machines tab's bar on iPhone, no title: on the left the coordinator's session as a ring, in the middle Machines
    /// and Agents on one glass capsule, on the right the plus and your Mochi, which opens Account.
    struct MachinesBar: ToolbarContent {
        @Binding var page: MachinesPage
        let session: Double?
        let add: () -> Void
        let account: () -> Void

        var body: some ToolbarContent {
            if let session {
                ToolbarItem(placement: .topBarLeading) {
                    Button {
                        page = .agents
                    } label: {
                        UsageRing(used: session, size: 28, line: 3) {
                            Text(verbatim: "\(Int((session * 100).rounded()))")
                                .font(Theme.mono(10, .semibold))
                                .foregroundStyle(Theme.text)
                        }
                    }
                    .accessibilityLabel("Coordinator, \(percent(session)) of the session used")
                    .accessibilityIdentifier("coordinator-usage")
                }
            }
            ToolbarItem(placement: .principal) {
                MachinesSwitch(page: $page)
            }
            .sharedBackgroundVisibility(.hidden)
            ToolbarItemGroup(placement: .topBarTrailing) {
                Button(action: add) {
                    Label("Add Machine", systemImage: "plus")
                }
                .accessibilityIdentifier("add-machine")
                Button(action: account) {
                    AccountMochi(size: 32)
                }
                .accessibilityLabel("Account")
                .accessibilityIdentifier("machines-account")
            }
        }
    }
#endif

/// Machines and Agents: the chosen one on a lighter capsule inside one glass capsule.
struct MachinesSwitch: View {
    @Binding var page: MachinesPage
    @Namespace private var pick

    var body: some View {
        HStack(spacing: 2) {
            ForEach(MachinesPage.allCases, id: \.self) { p in
                let on = page == p
                Button {
                    withAnimation(.move) { page = p }
                } label: {
                    Text(p.rawValue)
                        .font(.scaled(size: 15, weight: .semibold))
                        .foregroundStyle(on ? Theme.text : Theme.text2)
                        .padding(.horizontal, 16)
                        .frame(height: 36)
                        .background {
                            if on { Capsule().fill(Theme.segmentOn).matchedGeometryEffect(id: "on", in: pick) }
                        }
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(on ? .isSelected : [])
                .accessibilityIdentifier("open-\(p.rawValue.lowercased())")
            }
        }
        .padding(4)
        .glassEffect(Theme.glass, in: .capsule)
        .sensoryFeedback(.selection, trigger: page)
    }
}
