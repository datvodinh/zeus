import SwiftUI

public struct PanelBack: View {
    private let radius: CGFloat

    public init(_ radius: CGFloat) {
        self.radius = radius
    }

    public var body: some View {
        Theme.rounded(radius).fill(Theme.panel)
            .shadow(color: Theme.shadow(dark: 0.3, light: 0.06), radius: 3, y: 2)
            .shadow(color: Theme.shadow(dark: 0.45, light: 0.1), radius: 15, y: 10)
    }
}

public struct PanelRim: View {
    private let radius: CGFloat

    public init(_ radius: CGFloat) {
        self.radius = radius
    }

    public var body: some View { Theme.rounded(radius).strokeBorder(Theme.rim, lineWidth: 1).allowsHitTesting(false) }
}

private struct Panel: ViewModifier {
    let radius: CGFloat

    func body(content: Content) -> some View {
        content
            .environment(\.ground, .pane)
            .clipShape(Theme.rounded(radius))
            .background { PanelBack(radius) }
            .overlay { PanelRim(radius) }
    }
}

private struct Floating: ViewModifier {
    let radius: CGFloat

    func body(content: Content) -> some View {
        let shape = Theme.rounded(radius)
        content
            .environment(\.ground, .sheet)
            .clipShape(shape)
            .background {
                shape.fill(Theme.sheet)
                    .shadow(color: Theme.shadow(dark: 0.3, light: 0.07), radius: 4, y: 2)
                    .shadow(color: Theme.shadow(dark: 0.55, light: 0.17), radius: 25, y: 18)
            }
            .overlay { shape.strokeBorder(Theme.line(dark: 0.1, light: 0.07), lineWidth: 0.5).allowsHitTesting(false) }
    }
}

extension View {
    public func panel(_ radius: CGFloat? = nil) -> some View { modifier(Panel(radius: radius ?? Kit.now.radius.card)) }

    public func floating(_ radius: CGFloat? = nil) -> some View { modifier(Floating(radius: radius ?? Kit.now.radius.ask)) }

    public func glassCapsule(pressed: Bool = true) -> some View {
        glassEffect(pressed ? .regular.interactive() : .regular, in: .capsule)
    }
}
