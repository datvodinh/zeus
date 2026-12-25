import SwiftUI

extension Theme {
    public static func rounded(_ radius: CGFloat) -> RoundedRectangle { RoundedRectangle(cornerRadius: radius, style: .continuous) }

    static let litTop = line(dark: 0.1, light: 0)
    static let litSide = line(dark: 0.03, light: 0.03)
}

struct Lit<S: InsettableShape>: ViewModifier {
    @Environment(\.colorScheme) private var scheme
    let shape: S
    let fill: Color
    let on: Bool

    func body(content: Content) -> some View {
        content
            .background {
                if Trial.off("shadow") {
                    shape.fill(fill)
                } else {
                    shape.fill(fill)
                        .shadow(color: Theme.shadow(dark: 0, light: on ? 0.04 : 0), radius: 1, y: 1)
                        .shadow(color: Theme.shadow(dark: 0, light: on ? 0.035 : 0), radius: 10, y: 6)
                }
            }
            .overlay {
                if !Trial.off("rim") { ZStack {
                    shape.strokeBorder(Theme.litSide, lineWidth: 0.5)
                    if scheme == .dark {
                        shape.strokeBorder(Theme.litTop, lineWidth: 0.5)
                            .mask { LinearGradient(colors: [Theme.mask, .clear], startPoint: .top, endPoint: .center) }
                    }
                }
                .opacity(on ? 1 : 0)
                .allowsHitTesting(false) }
            }
    }
}

private struct Card: ViewModifier {
    let radius: CGFloat?
    @Environment(\.ground) private var ground

    func body(content: Content) -> some View {
        let shape = Theme.rounded(radius ?? Kit.now.radius.card)
        content
            .environment(\.ground, ground == .page ? .card : ground)
            .unless("clip") { $0.clipShape(shape) }
            .modifier(Lit(shape: shape, fill: ground.fill, on: ground == .page))
    }
}

extension View {
    public func card(_ radius: CGFloat? = nil) -> some View { modifier(Card(radius: radius)) }

    public func well(_ radius: CGFloat? = nil) -> some View {
        background(Theme.well, in: Theme.rounded(radius ?? Kit.now.radius.inner))
    }

    public func pictured(_ radius: CGFloat? = nil) -> some View {
        let shape = Theme.rounded(radius ?? Kit.now.radius.inner)
        return clipShape(shape)
            .overlay { shape.strokeBorder(Theme.line(dark: 0.12, light: 0.1), lineWidth: 0.5).allowsHitTesting(false) }
    }

    public func previewShape(_ shape: some Shape) -> some View {
        #if os(iOS)
            contentShape(.contextMenuPreview, shape)
        #else
            self
        #endif
    }
}
