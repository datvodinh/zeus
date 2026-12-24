import DesignSystem
import SwiftUI

struct BoxLine: View {
    let words: String
    let id: String
    var cancelId = "chip-cancel"
    let cancel: () -> Void

    var body: some View {
        let side: CGFloat = Kit.pick(32, pad: 32, mac: 24)
        HStack(spacing: 8) {
            Text(words)
                .words(.sub)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: .leading)
                .accessibilityIdentifier(id)
            Button(action: cancel) {
                Image(systemName: "xmark")
                    .font(.system(size: Kit.pick(12, pad: 12, mac: 10), weight: .bold))
                    .foregroundStyle(Theme.text2)
                    .frame(width: side, height: side)
                    .contentShape(Circle().inset(by: -4))
            }
            .buttonStyle(.press)
            .accessibilityLabel("Cancel")
            .accessibilityIdentifier(cancelId)
        }
        .padding(.leading, Kit.pick(20, pad: 18, mac: 18))
        .padding(.trailing, 8)
        .padding(.top, 8)
        .frame(height: Kit.pick(40, pad: 40, mac: 34))
        .transition(.opacity)
    }
}
