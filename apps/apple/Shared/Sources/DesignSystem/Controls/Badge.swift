import SwiftUI

public struct Badge: View {
    private let count: Int

    public init(_ count: Int) {
        self.count = count
    }

    public var body: some View {
        let side: CGFloat = Kit.pick(19, pad: 22, mac: 18)
        Text(count > 99 ? "99+" : "\(count)")
            .font(.system(size: CGFloat(Kit.pick(12, pad: 13, mac: 11)).grown, weight: .bold))
            .monospacedDigit()
            .foregroundStyle(Theme.onAccent)
            .padding(.horizontal, 5)
            .frame(minWidth: side.grown, minHeight: side.grown)
            .background(Theme.accent, in: .capsule)
            .contentTransition(.numericText(value: Double(count)))
            .animation(.settle, value: count)
    }
}
