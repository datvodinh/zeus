import DesignSystem
import Mochi
import SwiftUI

struct TitleCapsule: View {
    @Environment(\.connecting) private var connecting
    let title: BarName
    var action: (() -> Void)?

    var body: some View {
        let hidden = title.late && !connecting && title.field == nil
        shown
            .opacity(hidden ? 0 : 1)
            .scaleEffect(hidden ? 0.94 : 1)
            .allowsHitTesting(!hidden)
            .accessibilityHidden(true, isEnabled: hidden)
            .animation(.settle, value: hidden)
    }

    @ViewBuilder private var shown: some View {
        if let field = title.field {
            AtMost(252) { field.padding(.horizontal, 18) }.frame(height: 44).glassEffect(.regular, in: .capsule)
        } else if let menu = title.menu {
            Menu {
                menu
            } label: {
                words
            }
            .menuStyle(.button)
            .buttonStyle(.press)
            .glassEffect(.regular.interactive(), in: .capsule)
            .accessibilityLabel(said)
            .accessibilityIdentifier(title.id)
        } else if let action {
            Button(action: action) { words }
                .buttonStyle(.press)
                .glassEffect(.regular.interactive(), in: .capsule)
                .accessibilityLabel(said)
                .accessibilityIdentifier(title.id)
        } else {
            words
                .glassEffect(.regular, in: .capsule)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier(title.id)
        }
    }

    private var said: String { title.label.isEmpty ? title.name : title.label }

    private var words: some View {
        AtMost(252) { line }
            .frame(height: 44)
            .contentShape(Capsule())
    }

    private var line: some View {
        HStack(spacing: 8) {
            if let look = title.look { Face(look, mood: title.mood, size: 32) }
            Text(connecting ? "Connecting" : title.name)
                .font(.role(.strong))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .truncationMode(title.closes ? .middle : .tail)
            if !title.extra.isEmpty, !connecting {
                Text(title.extra).font(.role(.strong)).monospacedDigit().foregroundStyle(Theme.text2).fixedSize()
            }
        }
        .padding(.leading, title.look == nil ? 18 : 6)
        .padding(.trailing, title.look == nil ? 18 : 16)
    }
}
