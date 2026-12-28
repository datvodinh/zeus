import SwiftUI

/// The one line between the parts of a window.
public struct Seam: View {
    nonisolated public static let wide: CGFloat = 1

    private let axis: Axis

    public init(_ axis: Axis) {
        self.axis = axis
    }

    public var body: some View {
        Rectangle()
            .fill(Theme.seam)
            .frame(width: axis == .vertical ? Self.wide : nil, height: axis == .horizontal ? Self.wide : nil)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}
