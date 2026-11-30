import DesignSystem
import SwiftUI

/// The sheet's head: close on the left (back on the Agents page) and the title centered.
struct AddMachineHeader: View {
    @Binding var agents: Bool
    let close: () -> Void

    var body: some View {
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
        .animation(.easeInOut(duration: 0.2), value: agents)
    }
}
