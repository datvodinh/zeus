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
            .accessibilityLabel(title.said)
            .accessibilityIdentifier(title.id)
        } else if let action {
            Button(action: action) { words }
                .buttonStyle(.press)
                .glassEffect(.regular.interactive(), in: .capsule)
                .accessibilityLabel(title.said)
                .accessibilityValue(title.extra)
                .accessibilityIdentifier(title.id)
        } else {
            words
                .glassEffect(.regular, in: .capsule)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier(title.id)
        }
    }

    private var words: some View {
        Group {
            if let width = title.width {
                line.frame(minWidth: 0, idealWidth: width, maxWidth: width)
            } else {
                AtMost(252) { line }
            }
        }
        .frame(height: 44)
        .contentShape(Capsule())
    }

    private var line: some View {
        HStack(spacing: 8) {
            if let look = title.look { Face(look, mood: title.mood, size: BarName.face) }
            Text(connecting ? "Connecting" : title.name)
                .font(.role(.strong))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .truncationMode(title.closes ? .middle : .tail)
                .layoutPriority(1)
            if title.width != nil { Spacer(minLength: 0).padding(.trailing, -8) }
            if !title.extra.isEmpty, !connecting {
                Text(title.extra)
                    .font(.role(title.width == nil ? .strong : .small))
                    .monospacedDigit()
                    .foregroundStyle(title.width == nil ? Theme.text2 : Theme.text3)
                    .contentTransition(.numericText())
                    .fixedSize()
            }
        }
        .animation(.settle, value: title.extra)
        .padding(.leading, title.look == nil ? 18 : 6)
        .padding(.trailing, title.look == nil ? 18 : title.width == nil ? 16 : 14)
    }
}
