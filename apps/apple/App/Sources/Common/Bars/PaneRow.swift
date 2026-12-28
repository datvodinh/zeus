import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var titleRoom: CGFloat = 360
}

/// The bar over the pane. The pane's own button stands over its end (`StandingToggle`, `DeskTools`).
struct PaneRow<Title: View, Buttons: View>: View {
    @Environment(\.deskWidths) private var widths
    @Environment(\.paneEdge) private var edge
    @Environment(\.ground) private var ground
    let back: (() -> Void)?
    let hasButtons: Bool
    let aside: CGFloat
    let title: Title
    var beside: [AnyView] = []
    let buttons: Buttons

    var body: some View {
        let icons = CGFloat(beside.count + (hasButtons ? 1 : 0) + (back == nil ? 0 : 1))
        let start = ground == .float && back == nil ? Kit.paneSide : BarLine.inset - edge
        let taken = start + BarLine.ends + icons * (BarLine.side + BarLine.gap) + aside
        HStack(spacing: BarLine.gap) {
            if let back {
                Button(action: back) { Image(systemName: "chevron.left") }
                    .help("Back (\u{2318}[)")
                    .accessibilityLabel("Back")
                    .accessibilityIdentifier("pane-back")
            }
            title.environment(\.titleRoom, max(60, (widths?.bar ?? 380) - taken))
                .frame(maxWidth: .infinity, alignment: .leading)
                .layoutPriority(1)
            ForEach(beside.indices, id: \.self) { beside[$0] }
            if hasButtons { buttons }
        }
        .padding(.leading, start)
        .padding(.trailing, BarLine.ends - edge)
    }
}
