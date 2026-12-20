import DesignSystem
import SwiftUI

/// The sheet's head: close on the left (back on the Agents page) and the title centered. The Mac's dialog leads with
/// the title, has Cancel beside its buttons in place of the close, and keeps only the Agents page's back.
struct AddMachineHeader: View {
    @Binding var agents: Bool
    let close: () -> Void

    var body: some View {
        if DeskLook.pointer {
            HStack(spacing: 4) {
                if agents {
                    BackCircle { agents = false }.accessibilityIdentifier("agents-back")
                }
                Text(agents ? "Agents" : "Add a Machine")
                    .font(.mac(size: DeskLook.title, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .contentTransition(.opacity)
                    .accessibilityAddTraits(.isHeader)
                Spacer(minLength: 0)
            }
            .frame(minHeight: DeskLook.control)
            .padding(.top, 8)
            .animation(.fade, value: agents)
        } else {
            centered
        }
    }

    private var centered: some View {
        ZStack {
            Text(agents ? "Agents" : "Add a Machine")
                .font(.scaled(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .contentTransition(.opacity)
                .padding(.horizontal, 52)
            HStack {
                RoundGlass(action: { if agents { agents = false } else { close() } }) {
                    Image(systemName: agents ? "chevron.left" : "xmark").contentTransition(.symbolEffect(.replace))
                }
                .accessibilityLabel(agents ? "Back" : "Close")
                .accessibilityIdentifier(agents ? "agents-back" : "add-machine-close")
                Spacer()
            }
        }
        .padding(.top, 6)
        .animation(.fade, value: agents)
    }
}
