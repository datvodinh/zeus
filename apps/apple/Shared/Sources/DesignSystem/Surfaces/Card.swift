import SwiftUI
import Tokens

extension Theme {
    public static func rounded(_ radius: CGFloat) -> RoundedRectangle { RoundedRectangle(cornerRadius: radius, style: .continuous) }

    /// A thin line around a card. In the dark it is light, and lighter still at the top.
    static let ring = LinearGradient(colors: [edge(dark: 0.127), edge(dark: 0.03)], startPoint: .top, endPoint: .center)
    static let ringLine: CGFloat = 0.5

    private static func edge(dark: Double) -> Color {
        Color(
            light: Tokens.nativeLightBg2.mix(with: Tokens.nativeLightOverlay, by: 0.03, in: .device),
            dark: Tokens.nativeColorBg2.mix(with: Tokens.nativeColorOverlay, by: dark, in: .device))
    }
}

/// The ring is a shape of its own under the fill, which leaves its edge free. A line over the content needs a mask for
/// its light, and a page of masks is too much to draw in every frame of a scroll.
struct Lit<S: InsettableShape>: ViewModifier {
    let shape: S
    let fill: Color
    let on: Bool

    func body(content: Content) -> some View {
        content.background {
            if on, CardTrial.ring {
                if CardTrial.shadow {
                    shape.fill(
                        Theme.ring
                            .shadow(.drop(color: Theme.shadow(dark: 0, light: 0.04), radius: 1, y: 1))
                            .shadow(.drop(color: Theme.shadow(dark: 0, light: 0.035), radius: 10, y: 6)))
                } else {
                    shape.fill(Theme.ring)
                }
            }
            shape.inset(by: on ? Theme.ringLine : 0).fill(fill)
        }
    }
}

/// Trial only: cards without their surface, or without a part of it.
@MainActor
public enum CardTrial {
    public static var bare = false
    public static var ring = true
    public static var shadow = true
    public static var cut = true
}

private struct Card: ViewModifier {
    let radius: CGFloat?
    let words: Bool
    @Environment(\.ground) private var ground

    @ViewBuilder func body(content: Content) -> some View { if CardTrial.bare { content } else { whole(content) } }

    private func whole(_ content: Content) -> some View {
        let shape = Theme.rounded(radius ?? Kit.now.radius.card)
        let on = ground == .page
        return
            content
            .environment(\.ground, on ? .card : ground)
            .clipShape(words || !CardTrial.cut ? AnyShape(Rectangle()) : AnyShape(shape.inset(by: on ? Theme.ringLine : 0)))
            .modifier(Lit(shape: shape, fill: ground.fill, on: on))
    }
}

extension View {
    /// `words` is for a card whose content stays clear of its corners: they need no cutting then, which has its price
    /// in every frame.
    public func card(_ radius: CGFloat? = nil, words: Bool = false) -> some View { modifier(Card(radius: radius, words: words)) }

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
