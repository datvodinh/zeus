import DesignSystem
import SwiftUI

/// A page's title on the toolbar line: 15 semibold and leading on the Mac, 17 semibold and centered on the iPad.
struct DeskTitle: View {
    let text: String

    var body: some View {
        Text(text)
            .font(.mac(size: DeskLook.pick(DeskLook.title, pad: 17), weight: .semibold))
            .foregroundStyle(Theme.text)
            .lineLimit(1)
            .padding(.horizontal, DeskLook.pick(6, pad: 0))
            .accessibilityAddTraits(.isHeader)
            .accessibilityIdentifier("page-title")
    }
}

/// The Mac's title leads its toolbar, so nothing holds the center: an empty centered item keeps a page's buttons
/// at the trailing end, where the system lays out what follows the center.
struct DeskBarCenter: ToolbarContent {
    var body: some ToolbarContent {
        ToolbarItem(placement: .principal) { Color.clear.frame(width: 1, height: 1).accessibilityHidden(true) }
            .sharedBackgroundVisibility(.hidden)
    }
}

/// The soft edge under the toolbar line (mac-spec, Main column): the window's gray behind the toolbar, gone by 56
/// from the top, where a page's first row rests (a longer fade grayed the top of the white failed-run card). It
/// stands in for the system's scroll edge, which draws a lighter band as wide as the column.
struct DeskTopFade: View {
    var body: some View {
        VStack(spacing: 0) {
            LinearGradient(
                stops: [.init(color: Theme.bg, location: 0), .init(color: Theme.bg, location: 0.7), .init(color: Theme.bg.opacity(0), location: 1)],
                startPoint: .top, endPoint: .bottom
            )
            .frame(height: 56)
            Spacer(minLength: 0)
        }
        .ignoresSafeArea(edges: .top)
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }
}

extension View {
    /// The desk.s own soft edge under the toolbar, in place of the system's.
    func deskEdge() -> some View {
        scrollEdgeEffectHidden(true, for: .top).overlay { DeskTopFade() }
    }

    /// A root page of the main column: its title on the toolbar line, the page kept to the reading column.
    func deskPage(_ title: String, limit: CGFloat = DeskMetrics.column) -> some View {
        deskEdge()
            .modifier(DeskColumn(limit: limit))
            .toolbar {
                ToolbarItem(placement: DeskLook.pointer ? .navigation : .principal) { DeskTitle(text: title) }
                    .sharedBackgroundVisibility(.hidden)
                if DeskLook.pointer { DeskBarCenter() }
            }
    }
}
