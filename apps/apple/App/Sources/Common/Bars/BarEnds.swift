import ClientKit
import DesignSystem
import SwiftUI

enum BarHost { case alone, column, cover }

extension EnvironmentValues {
    @Entry var barHost = BarHost.alone
    @Entry var covered = false
}

/// The line every top bar of the desk stands on: round buttons of one size, as far from each other and from the edges of
/// their panel everywhere, with the page's title in the same middle.
enum BarLine {
    static var side: CGFloat { Kit.pick(44, pad: 44, mac: 28) }
    static var inset: CGFloat { Kit.pick(12, pad: 12, mac: 8) }
    static let gap: CGFloat = 8
    /// How far a panel stands from the window's edge.
    static let panel: CGFloat = 8
    /// An iPad's bar with the room it keeps free above and below its buttons.
    static var high: CGFloat { inset + side + 4 }
}

struct SideToggle: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    var inside = false

    var body: some View {
        let what = inside ? "Hide Sidebar" : "Show Sidebar"
        let waiting = inside ? 0 : client.inbox().waiting
        if !inside || nav.sideShown || !Kit.pointer {
            Button {
                withAnimation(.travel) { nav.showSide(!inside) }
            } label: {
                Image(systemName: "sidebar.left")
            }
            .overlay(alignment: .topTrailing) { if waiting > 0 { Waiting(count: waiting) } }
            .help("\(what) (\u{2303}\u{2318}S)")
            .accessibilityLabel(what)
            .accessibilityValue(waiting > 0 ? "\(waiting) waiting" : "")
            .accessibilityIdentifier(inside ? "hide-sidebar" : "show-sidebar")
        }
    }

    private struct Waiting: View {
        let count: Int

        var body: some View {
            Badge(count)
                .fixedSize()
                .background { if !Kit.pointer { Capsule().fill(Theme.bg).padding(-2) } }
                .offset(x: Kit.pick(3, pad: 3, mac: 8), y: Kit.pick(-3, pad: -3, mac: -6))
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }
    }
}

struct SearchButton: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        Button {
            nav.select(.search)
        } label: {
            Image(systemName: "magnifyingglass")
        }
        .help("Search (\u{2318}K)")
        .accessibilityLabel("Search")
        .accessibilityIdentifier("side-search")
    }
}

struct PaneToggle: View {
    @Environment(Nav.self) private var nav
    /// The pane brings its own, and a Mac's toolbar moves the one it takes away before that is gone.
    var leaves = false

    var body: some View {
        let what = "\(nav.paneShown ? "Hide" : "Show") \(nav.tab == .projects ? "Threads" : "Details")"
        if !leaves || !nav.paneShown {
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
}

struct BarIcon: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View { Drawn(configuration: configuration) }

    private struct Drawn: View {
        @Environment(\.isEnabled) private var enabled
        @State private var over = false
        let configuration: Configuration

        var body: some View {
            configuration.label
                .modifier(BarRound(over: over, down: configuration.isPressed))
                .opacity(enabled ? 1 : 0.4)
                .onHover { over = $0 && Kit.pointer }
        }
    }
}

struct BarRound: ViewModifier {
    let over: Bool
    let down: Bool

    func body(content: Content) -> some View {
        content
            .font(.system(size: Kit.pick(17, pad: 16, mac: 13), weight: .semibold))
            .foregroundStyle(Theme.text)
            .frame(width: BarLine.side, height: BarLine.side)
            .background(over ? Theme.hover : .clear, in: .circle)
            .contentShape(Circle())
            .glassEffect(.regular.interactive(), in: .circle)
            .scaleEffect(down ? 0.94 : 1)
            .animation(down ? .easeOut(duration: 0.09) : .snap, value: down)
    }
}
