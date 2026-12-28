import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var titleRoom: CGFloat = 360
}

/// The bar over the pane. The pane's own button stands over its end (`StandingToggle`, `DeskTools`).
struct PaneRow<Title: View, Buttons: View>: View {
    @Environment(\.deskWidths) private var widths
    @Environment(\.paneEdge) private var edge
    let back: (() -> Void)?
    let hasButtons: Bool
    let aside: CGFloat
    let lead: CGFloat
    let title: Title
    var beside: [AnyView] = []
    let buttons: Buttons

    /// A Mac's title begins right behind the arrow of the button that goes back.
    private static var close: CGFloat { Kit.pick(0, pad: 0, mac: 14) }

    var body: some View {
        let start = back == nil ? BarLine.words - lead : Kit.pick(16, pad: 16, mac: 11)
        let icons = CGFloat(beside.count + (hasButtons ? 1 : 0) + (back == nil ? 0 : 1))
        let taken = start + BarLine.ends + icons * (BarLine.side + BarLine.gap) - (back == nil ? 0 : Self.close) + aside
        HStack(spacing: BarLine.gap) {
            if let back {
                Button(action: back) { Image(systemName: "chevron.left") }
                    .help("Back (\u{2318}[)")
                    .accessibilityLabel("Back")
                    .accessibilityIdentifier("pane-back")
                    .padding(.trailing, -Self.close)
            }
            title.environment(\.titleRoom, max(60, (widths?.bar ?? 380) - taken)).layoutPriority(1)
            Spacer(minLength: 0)
            ForEach(beside.indices, id: \.self) { beside[$0] }
            if hasButtons { buttons }
        }
        .padding(.leading, start)
        .padding(.trailing, BarLine.ends - edge)
    }
}
