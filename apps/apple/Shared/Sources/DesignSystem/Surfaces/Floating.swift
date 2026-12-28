import SwiftUI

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
    public func floating(_ radius: CGFloat? = nil) -> some View { modifier(Floating(radius: radius ?? Kit.now.radius.ask)) }
}
