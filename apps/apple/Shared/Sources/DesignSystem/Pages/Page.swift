import SwiftUI

public struct Page<Content: View>: View {
    private let spacing: CGFloat?
    private let low: CGFloat
    private let content: Content

    public init(spacing: CGFloat? = nil, low: CGFloat = 40, @ViewBuilder content: () -> Content) {
        self.spacing = spacing
        self.low = low
        self.content = content()
    }

    public var body: some View {
        ScrollView {
            VStack(spacing: spacing ?? Kit.now.gap) { content }
                .paged()
                .padding(.bottom, low)
        }
        .screen()
    }
}

private struct Paged: ViewModifier {
    @Environment(\.ground) private var ground

    func body(content: Content) -> some View {
        content
            .padding(.horizontal, ground == .pane ? Kit.paneSide : Kit.pick(16, pad: 28, mac: 28))
            .padding(.top, ground == .pane ? Kit.paneTop : Kit.pick(2, pad: 8, mac: 12))
            .frame(maxWidth: Kit.wide && ground != .pane ? 696 : .infinity)
            .frame(maxWidth: .infinity)
    }
}

extension View {
    public func paged() -> some View { modifier(Paged()) }

    public func inlineTitle() -> some View {
        #if os(iOS)
            navigationBarTitleDisplayMode(.inline)
        #else
            self
        #endif
    }
}
