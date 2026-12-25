import DesignSystem
import SwiftUI

struct DownButton: View {
    let fresh: Bool
    let action: () -> Void

    var body: some View {
        let high: CGFloat = Kit.pick(44, pad: 44, mac: 32)
        Button(action: action) {
            HStack(spacing: 6) {
                Image(systemName: "arrow.down").font(.drawn(Kit.pick(fresh ? 15 : 17, pad: fresh ? 15 : 17, mac: 12), .semibold))
                if fresh { Text("New").font(.drawn(Kit.pick(15, pad: 15, mac: 12), .semibold)).transition(.opacity) }
            }
            .foregroundStyle(Theme.text)
            .frame(width: fresh ? Kit.pick(90, pad: 90, mac: 74) : high, height: high)
            .contentShape(Capsule())
        }
        .buttonStyle(.press)
        .floats(in: .capsule, touch: true)
        .accessibilityLabel(fresh ? "New, Scroll to Bottom" : "Scroll to Bottom")
        .accessibilityIdentifier("scroll-to-bottom")
    }
}
