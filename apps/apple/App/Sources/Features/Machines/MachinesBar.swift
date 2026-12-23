import ClientKit
import DesignSystem
import SwiftUI

/// The two pages of the Machines tab on iPhone.
enum MachinesPage: String, CaseIterable {
    case machines = "Machines"
    case agents = "Agents"
}

#if os(iOS)
    /// The Machines tab's bar on iPhone, no title: Machines and Agents on one glass capsule in the middle, on the right
    /// the plus (Add Machine, Connections) and your Mochi, which opens Account. The usage ring is on Agents.
    struct MachinesBar: ToolbarContent {
        @Binding var page: MachinesPage
        let add: () -> Void
        let connections: () -> Void
        let account: () -> Void

        var body: some ToolbarContent {
            ToolbarItem(placement: .principal) {
                MachinesSwitch(page: $page)
            }
            .sharedBackgroundVisibility(.hidden)
            ToolbarItemGroup(placement: .topBarTrailing) {
                Menu {
                    Button("Add Machine", systemImage: "plus", action: add)
                        .accessibilityIdentifier("menu-add-machine")
                    Button("Connections", systemImage: "link", action: connections)
                        .accessibilityIdentifier("open-credentials")
                } label: {
                    Image(systemName: "plus")
                }
                .accessibilityLabel("Add")
                .accessibilityIdentifier("machines-plus")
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
                    withAnimation(.settle) { page = p }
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
