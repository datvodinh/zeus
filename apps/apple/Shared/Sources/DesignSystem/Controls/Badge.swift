import SwiftUI

public struct Badge: View {
    private let count: Int

    public init(_ count: Int) {
        self.count = count
    }

    public var body: some View {
        let side: CGFloat = Kit.pick(19, pad: 19, mac: 16)
        Text(count > 99 ? "99+" : "\(count)")
            .font(.system(size: CGFloat(Kit.pick(12, pad: 12, mac: 11)).grown, weight: .bold))
            .monospacedDigit()
            .foregroundStyle(Theme.onAccent)
            .padding(.horizontal, Kit.pick(5, pad: 5, mac: 4))
            .frame(minWidth: side.grown, minHeight: side.grown)
            .background(Theme.accent, in: .capsule)
            .contentTransition(.numericText(value: Double(count)))
            .animation(.settle, value: count)
    }
}
