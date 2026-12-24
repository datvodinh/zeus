import SwiftUI

extension EnvironmentValues {
    @Entry public var asksInRow = false
}

public struct Capsules: ButtonStyle {
    enum Kind: Sendable { case quiet, main, bare, danger }

    var kind = Kind.quiet
    var fills = false
    var isSmall = false
    var isTall = false

    public var wide: Capsules { with { $0.fills = true } }
    public var small: Capsules { with { $0.isSmall = true } }
    public var tall: Capsules { with { $0.isTall = true } }

    private func with(_ change: (inout Capsules) -> Void) -> Capsules {
        var copy = self
        change(&copy)
        return copy
    }

    public func makeBody(configuration: Configuration) -> some View {
        Drawn(style: self, label: configuration.label, down: configuration.isPressed)
    }

    private struct Drawn<Label: View>: View {
        let style: Capsules
        let label: Label
        let down: Bool
        @State private var over = false
        @Environment(\.isEnabled) private var enabled
        @Environment(\.ground) private var ground
        @Environment(\.asksInRow) private var inRow

        var body: some View {
            let kit = Kit.now
            let fills = style.fills && !inRow
            label
                .font(font)
                .lineLimit(1)
                .minimumScaleFactor(0.8)
                .foregroundStyle(ink)
                .padding(.horizontal, style.isSmall ? Kit.pick(16, pad: 16, mac: 12) : Kit.pick(22, pad: 22, mac: 16))
                .frame(minWidth: inRow && !style.isSmall ? 76 : nil, maxWidth: fills ? .infinity : nil)
                .frame(height: (style.isSmall ? kit.smallButton : kit.button + (style.isTall ? Kit.pick(4, pad: 4, mac: 12) : 0)).grown)
                .background(ground(for: style.kind), in: .capsule)
                .brightness(over && enabled && style.kind != .bare ? 0.05 : 0)
                .contentShape(Capsule())
                .opacity(enabled ? 1 : 0.45)
                .scaleEffect(down ? 0.965 : 1)
                .animation(down ? .easeOut(duration: 0.09) : .snap, value: down)
                .animation(.fade, value: enabled)
                .onHover { over = $0 && Kit.pointer }
        }

        private var font: Font {
            let mac = Kit.pointer
            let weight: Font.Weight = mac && style.kind != .main ? .medium : .semibold
            return style.isSmall ? .role(.sub, weight) : .role(.body, weight)
        }

        private var ink: Color {
            switch style.kind {
            case .main: Theme.onAccent
            case .danger: Theme.danger
            case .quiet, .bare: Theme.text
            }
        }

        private func ground(for kind: Kind) -> Color {
            switch kind {
            case .main: Theme.accent
            case .bare: .clear
            case .quiet, .danger: ground.button
            }
        }
    }
}

extension ButtonStyle where Self == Capsules {
    public static var quiet: Capsules { Capsules() }
    public static var main: Capsules { Capsules(kind: .main) }
    public static var bare: Capsules { Capsules(kind: .bare) }
    public static var danger: Capsules { Capsules(kind: .danger) }
}
