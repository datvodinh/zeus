import DesignSystem
import SwiftUI

/// The Control view's bar: one glass capsule under the picture, or a rail beside it in Full Screen. Its items have no
/// fill of their own; only one that is on (Keyboard while the keys are up) is tinted. Like the tab bar it keeps its
/// size at every Text size: 56 across, items 44.
struct ControlBar<Items: View>: View {
    var vertical = false
    @ViewBuilder let items: () -> Items

    var body: some View {
        let layout = vertical ? AnyLayout(VStackLayout(spacing: 4)) : AnyLayout(HStackLayout(spacing: 4))
        layout { items() }
            .padding(6)
            .frame(width: vertical ? 56 : nil, height: vertical ? nil : 56)
            .glassEffect(Theme.glass, in: .capsule)
    }
}

/// One item of the bar: a glyph, with its words beside it where they fit.
struct ControlBarItem: View {
    let title: String
    let symbol: String
    var words = true
    var on = false
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            ControlBarLabel(title: title, symbol: symbol, words: words, on: on)
        }
        .buttonStyle(.plain)
        .accessibilityLabel(title)
    }
}

/// An item's face, also the label of the bar's menu.
struct ControlBarLabel: View {
    let title: String
    let symbol: String
    var words = true
    var on = false

    var body: some View {
        HStack(spacing: 6) {
            Image(systemName: symbol)
            if words { Text(title).lineLimit(1).fixedSize() }
        }
        .font(.system(size: 15, weight: .semibold))
        .foregroundStyle(Theme.text)
        .padding(.horizontal, words ? 14 : 0)
        .frame(minWidth: 44)
        .frame(height: 44)
        .background { if on { Capsule().fill(Theme.overlay(0.17)) } }
        .contentShape(Capsule())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(title)
    }
}
