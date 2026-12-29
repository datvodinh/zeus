import DesignSystem
import SwiftUI

@MainActor
private enum Stood {
    static var at: [String: CGFloat] = [:]
}

/// Where you left what scrolls. A place of the desk is built again each time you go there, and stands in its first picture where
/// you left it.
struct KeepsScroll: ViewModifier {
    let page: String
    /// How much of the way from its beginning to its end.
    @State private var start: CGFloat

    init(page: String) {
        self.page = page
        _start = State(initialValue: Stood.at[page] ?? 0)
    }

    func body(content: Content) -> some View {
        if Kit.wide { content.modifier(Stands(page: page, start: start)) } else { content }
    }
}

private struct Stands: ViewModifier {
    let page: String
    let start: CGFloat

    func body(content: Content) -> some View {
        content
            .defaultScrollAnchor(UnitPoint(x: 0.5, y: start), for: .initialOffset)
            .onScrollGeometryChange(for: CGFloat.self) {
                let way = $0.contentSize.height + $0.contentInsets.top + $0.contentInsets.bottom - $0.containerSize.height
                return way > 1 ? min(1, max(0, ($0.contentOffset.y + $0.contentInsets.top) / way)) : 0
            } action: { _, now in
                Stood.at[page] = now
            }
    }
}
