import SwiftUI

public struct Press: ButtonStyle {
    public init() {}

    public func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .geometryGroup()
            .scaleEffect(configuration.isPressed ? 0.965 : 1)
            .animation(configuration.isPressed ? .easeOut(duration: 0.09) : .snap, value: configuration.isPressed)
    }
}

public struct RowPress: ButtonStyle {
    let radius: CGFloat
    let on: Bool

    public init(radius: CGFloat = 0, on: Bool = false) {
        self.radius = radius
        self.on = on
    }

    public func makeBody(configuration: Configuration) -> some View {
        Pressed(label: configuration.label, down: configuration.isPressed, radius: radius, on: on)
    }

    private struct Pressed<Label: View>: View {
        let label: Label
        let down: Bool
        let radius: CGFloat
        let on: Bool
        @State private var over = false
        @Environment(\.isEnabled) private var enabled
        @Environment(\.ground) private var ground

        var body: some View {
            let shape = Theme.rounded(radius)
            label
                .environment(\.ground, on && ground == .page ? .card : ground)
                .contentShape(shape)
                .background { shape.fill(down ? Theme.down : on ? Theme.lens : over ? Theme.hover : .clear) }
                .animation(.easeOut(duration: down ? 0.05 : 0.3), value: down)
                .animation(.easeOut(duration: 0.12), value: over)
                .unless("press") { $0.onHover { over = $0 && Kit.pointer && enabled } }
                .geometryGroup()
        }
    }
}

extension ButtonStyle where Self == Press {
    public static var press: Press { Press() }
}

extension ButtonStyle where Self == RowPress {
    public static var row: RowPress { RowPress() }

    public static func row(_ radius: CGFloat, on: Bool = false) -> RowPress { RowPress(radius: radius, on: on) }
}
