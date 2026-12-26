import DesignSystem
import SwiftUI

struct FoldLine: View {
    @Environment(\.feedPlace) private var place
    let words: String
    @Binding var open: Bool

    var body: some View {
        FoldButton(open: $open) {
            HStack(spacing: 6) {
                Text(words).lineLimit(1)
                FoldMark(open: open)
            }
            .font(.system(size: TextScale.shared.font(Kit.pick(15, pad: 15, mac: 13)), weight: .medium))
            .foregroundStyle(Theme.text2)
            .padding(.leading, place.inThread ? 2 : Kit.pick(18, pad: 16, mac: 14))
            .padding(.vertical, Kit.pick(3, pad: 3, mac: 1))
            .contentShape(Rectangle())
        }
        .buttonStyle(.lightPress)
    }
}

struct FoldMark: View {
    let open: Bool

    var body: some View {
        Image(systemName: "chevron.right")
            .font(.system(size: Kit.pick(11, pad: 11, mac: 9), weight: .bold))
            .rotationEffect(.degrees(open ? 90 : 0))
            .animation(.snap, value: open)
            .accessibilityHidden(true)
    }
}
