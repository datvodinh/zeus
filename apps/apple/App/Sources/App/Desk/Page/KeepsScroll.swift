import DesignSystem
import SwiftUI

@MainActor
private enum Stood {
    static var at: [String: CGFloat] = [:]
}

/// Where you left what scrolls. A place of the desk is built again each time you go there, and stands in its first picture where
/// you left it. For that its height has to be known by then: it is no lazy stack, or one whose rows are all as high as the first.
struct KeepsScroll: ViewModifier {
    /// None for what is never built again.
    let page: String?
    /// How much of the way from its beginning to its end.
    @State private var start: CGFloat

    init(page: String?) {
        self.page = page
        _start = State(initialValue: page.flatMap { Stood.at[$0] } ?? 0)
    }

    func body(content: Content) -> some View {
        if Kit.wide, let page { content.modifier(Stands(page: page, start: start)) } else { content }
    }
}

private struct Stands: ViewModifier {
    let page: String
    let start: CGFloat

    func body(content: Content) -> some View {
        content
            .defaultScrollAnchor(UnitPoint(x: 0.5, y: start), for: .initialOffset)
            .onScrollGeometryChange(for: CGFloat.self) {
                // The size of the container leaves out what lies under a bar, so the way is the sum of what is above and below.
                let above = max(0, $0.contentOffset.y + $0.contentInsets.top)
                let below = max(0, $0.contentSize.height + $0.contentInsets.bottom - $0.visibleRect.maxY)
                return above + below > 1 ? above / (above + below) : 0
            } action: { _, now in
                Stood.at[page] = now
            }
    }
}
