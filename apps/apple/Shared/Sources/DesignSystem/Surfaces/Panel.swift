import SwiftUI

/// What a pane that floats over the window stands on. Its line is what shows of a fill under another: a line of more than one
/// color is painted by the processor, as large as the whole panel, and again at each step of an edge that is dragged.
public struct PanelBack: View {
    /// How wide the line is. What lies on the panel has to leave it free.
    public static let line: CGFloat = 1

    private let radius: CGFloat

    public init(_ radius: CGFloat) {
        self.radius = radius
    }

    public var body: some View {
        let shape = Theme.rounded(radius)
        ZStack {
            shape.fill(Theme.raised)
                .shadow(color: Theme.shadow(dark: 0.3, light: 0.06), radius: 3, y: 2)
                .shadow(color: Theme.shadow(dark: 0.45, light: 0.1), radius: 15, y: 10)
            shape.fill(Theme.rim)
            shape.inset(by: Self.line).fill(Theme.raised)
        }
    }
}
