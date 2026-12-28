import DesignSystem
import SwiftUI

/// How wide a pane is, and with it the bar over it. An object, because everything in the pane is gone through for a change
/// of the environment itself, at each step of its edge.
@MainActor
@Observable
final class PaneRoom {
    var width: CGFloat = 400
    /// Its width while you drag its edge.
    var dragged: Double?

    var bar: CGFloat { (dragged.map { CGFloat($0) } ?? width) - BarLine.panel }
}

extension EnvironmentValues {
    @Entry var paneRoom: PaneRoom?
    @Entry var titleRoom: CGFloat = 360
}

struct PaneRow<Title: View, Buttons: View>: View {
    let room: PaneRoom?
    let end: CGFloat
    let tail: CGFloat
    let back: (() -> Void)?
    let hasButtons: Bool
    let title: Title
    var beside: [AnyView] = []
    let buttons: Buttons

    var body: some View {
        let icons = CGFloat(beside.count + (hasButtons ? 1 : 0) + (back == nil ? 0 : 1))
        let taken = BarLine.inset + end + icons * (BarLine.side + BarLine.gap)
        HStack(spacing: BarLine.gap) {
            if let back {
                Button(action: back) { Image(systemName: "chevron.left") }
                    .help("Back (\u{2318}[)")
                    .accessibilityLabel("Back")
                    .accessibilityIdentifier("pane-back")
            }
            title.environment(\.titleRoom, max(60, (room?.bar ?? 380) - taken)).layoutPriority(1)
            Spacer(minLength: 0)
            ForEach(beside.indices, id: \.self) { beside[$0] }
            if hasButtons { buttons }
        }
        .menuStyle(.button)
        .buttonStyle(BarIcon())
        .padding(.trailing, tail)
    }
}
