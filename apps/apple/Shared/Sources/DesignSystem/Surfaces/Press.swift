import SwiftUI

#if os(macOS)
    import AppKit
#endif

public struct Press: ButtonStyle {
    public init() {}

    public func makeBody(configuration: Configuration) -> some View { configuration.label.modifier(PressLook(down: configuration.isPressed)) }
}

public struct RowPress: ButtonStyle {
    let radius: CGFloat
    let on: Bool

    public init(radius: CGFloat = 0, on: Bool = false) {
        self.radius = radius
        self.on = on
    }

    public func makeBody(configuration: Configuration) -> some View {
        configuration.label.modifier(RowLook(down: configuration.isPressed, radius: radius, on: on))
    }
}

public struct PressLook: ViewModifier {
    let down: Bool

    public func body(content: Content) -> some View {
        content
            .geometryGroup()
            .scaleEffect(down ? 0.965 : 1)
            .animation(down ? .easeOut(duration: 0.09) : .snap, value: down)
    }
}

public struct RowLook: ViewModifier {
    let down: Bool
    let radius: CGFloat
    let on: Bool
    @State private var over = false
    @Environment(\.isEnabled) private var enabled
    @Environment(\.ground) private var ground

    public func body(content: Content) -> some View {
        let shape = Theme.rounded(radius)
        content
            .environment(\.ground, on && ground.open ? .card : ground)
            .contentShape(shape)
            .background { shape.fill(down ? Theme.down : on ? marked : over ? Theme.hover : .clear) }
            .animation(.easeOut(duration: down ? 0.05 : 0.3), value: down)
            .animation(.easeOut(duration: 0.12), value: over)
            .onHover { over = $0 && Kit.pointer && enabled }
            .geometryGroup()
    }

    /// The pane's marked row looks like the sidebar's, whose gray shows through it.
    private var marked: Color { ground == .pane ? Theme.picked : Theme.lens }
}

extension ButtonStyle where Self == Press {
    public static var press: Press { Press() }
}

extension ButtonStyle where Self == RowPress {
    public static var row: RowPress { RowPress() }

    public static func row(_ radius: CGFloat, on: Bool = false) -> RowPress { RowPress(radius: radius, on: on) }
}

/// The two styles for a button in a row, which comes into view while a page scrolls.
#if os(macOS)
    extension PrimitiveButtonStyle where Self == Light<Press, PressLook> {
        public static var lightPress: Self { Light(Press()) { PressLook(down: $0) } }
    }

    extension PrimitiveButtonStyle where Self == Light<RowPress, RowLook> {
        public static var lightRow: Self { lightRow(0) }

        public static func lightRow(_ radius: CGFloat, on: Bool = false) -> Self {
            Light(RowPress(radius: radius, on: on)) { RowLook(down: $0, radius: radius, on: on) }
        }
    }

    /// SwiftUI's own button joins the order the Tab key goes through. Each one that comes into view then makes the window
    /// go through its toolbar, its menus and the menu bar, so that happens only for whoever has turned that order on.
    public struct Light<Whole: ButtonStyle, Look: ViewModifier>: PrimitiveButtonStyle {
        private let whole: Whole
        private let look: @MainActor (Bool) -> Look

        init(_ whole: Whole, look: @escaping @MainActor (Bool) -> Look) {
            self.whole = whole
            self.look = look
        }

        public func makeBody(configuration: Configuration) -> some View {
            if NSApplication.shared.isFullKeyboardAccessEnabled {
                Button(configuration).buttonStyle(whole)
            } else {
                Drawn(configuration: configuration, look: look)
            }
        }

        private struct Drawn: View {
            let configuration: Configuration
            let look: @MainActor (Bool) -> Look
            @State private var down = false
            @Environment(\.isEnabled) private var enabled

            var body: some View {
                VStack { configuration.label.modifier(look(down)) }
                    ._onButtonGesture(pressing: { down = $0 && enabled }, perform: { if enabled { configuration.trigger() } })
            }
        }
    }
#else
    extension ButtonStyle where Self == Press {
        public static var lightPress: Press { Press() }
    }

    extension ButtonStyle where Self == RowPress {
        public static var lightRow: RowPress { RowPress() }

        public static func lightRow(_ radius: CGFloat, on: Bool = false) -> RowPress { RowPress(radius: radius, on: on) }
    }
#endif
