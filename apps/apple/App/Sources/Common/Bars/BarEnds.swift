import ClientKit
import DesignSystem
import SwiftUI

enum BarHost { case alone, column, cover }

extension EnvironmentValues {
    @Entry var barHost = BarHost.alone
    @Entry var covered = false
}

/// The line every top bar of the desk stands on. On a Mac it is the window's own bar, with plain icons and one line under all
/// of it. On an iPad each button and each title is a piece of glass over the page.
enum BarLine {
    static var side: CGFloat { Kit.pick(44, pad: 44, mac: 28) }
    /// From the edge of a column to its last button.
    static var inset: CGFloat { Kit.pick(12, pad: 16, mac: 15) }
    static var gap: CGFloat { Kit.pick(8, pad: 8, mac: 9) }
    /// From the edge of a column to its words, also below the bar.
    static var words: CGFloat { Kit.paneSide }
    /// From the edge of a Mac's list to the button that hides it.
    static let listed: CGFloat = 13
    /// How far a title's words stand in from its own edge on a Mac, where that shows only under the pointer.
    static let lead: CGFloat = 8
    /// What the button of the pane takes at the end of its bar.
    static var ends: CGFloat { inset + side + gap }
    /// A Mac's bar, or an iPad's glass with the room it keeps free below.
    static var high: CGFloat { Kit.pointer ? Kit.now.bar : side + 4 }
}

struct SideToggle: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        let shown = nav.sideShown
        let what = shown ? "Hide Sidebar" : "Show Sidebar"
        Button {
            nav.showSide(!shown)
        } label: {
            Image(systemName: "sidebar.left")
        }
        .help("\(what) (\u{2303}\u{2318}S)")
        .accessibilityLabel(what)
        .accessibilityIdentifier(shown ? "hide-sidebar" : "show-sidebar")
    }
}

struct PaneToggle: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        let what = "\(nav.paneShown ? "Hide" : "Show") \(nav.tab == .projects ? "Threads" : "Details")"
        Button {
            nav.togglePane()
        } label: {
            Image(systemName: "sidebar.right")
        }
        .help("\(what) (\u{2325}\u{2318}I)")
        .accessibilityLabel(what)
        .accessibilityIdentifier("open-threads")
    }
}

struct BarIcon: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View { Drawn(configuration: configuration) }

    private struct Drawn: View {
        @Environment(\.isEnabled) private var enabled
        @State private var over = false
        let configuration: Configuration

        var body: some View {
            configuration.label
                .font(.system(size: Kit.pick(17, pad: 17, mac: 14), weight: Kit.pointer ? .medium : .semibold))
                .foregroundStyle(Kit.pointer && !over ? Theme.text2 : Theme.text)
                .frame(width: BarLine.side, height: BarLine.side)
                .background(over ? Theme.hover : .clear, in: .circle)
                .contentShape(Circle())
                .modifier(OnGlass(on: !Kit.pointer, shape: Circle(), touch: true))
                .scaleEffect(configuration.isPressed ? 0.94 : 1)
                .animation(configuration.isPressed ? .easeOut(duration: 0.09) : .snap, value: configuration.isPressed)
                .opacity(enabled ? 1 : 0.4)
                .onHover { over = $0 && Kit.pointer }
        }
    }
}

/// On an iPad what stands in a bar is of glass. `firm` is for glass with small words on it.
struct OnGlass<S: Shape>: ViewModifier {
    let on: Bool
    let shape: S
    var touch = false
    var firm = false

    func body(content: Content) -> some View { if on { content.floats(in: shape, touch: touch, firm: firm) } else { content } }
}
