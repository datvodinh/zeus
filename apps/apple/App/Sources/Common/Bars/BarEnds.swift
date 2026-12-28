import ClientKit
import DesignSystem
import SwiftUI

/// What a page stands in: nothing that has a bar of its own, a column of the desk, a cover of an iPad or a Mac's window with one page.
enum BarHost { case alone, column, cover, window }

extension EnvironmentValues {
    @Entry var barHost = BarHost.alone
    @Entry var covered = false
}

/// The line every top bar of the desk stands on. Each button and each title is a piece of glass over the page. On a Mac the
/// window's own three buttons stand on it too.
enum BarLine {
    static var side: CGFloat { Kit.pick(44, pad: 44, mac: 40) }
    /// From the edge of a column to its last button, as far as the glass is from the top of the window.
    static var inset: CGFloat { Kit.pick(12, pad: 16, mac: 10) }
    static let gap: CGFloat = 8
    /// What the button of the pane takes at the end of its bar.
    static var ends: CGFloat { inset + side + gap }
    /// The glass with the room it keeps free below, and on a Mac above it too.
    static var high: CGFloat { Kit.now.bar }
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
        .environment(\.ground, nav.paneShown && nav.paneFloats ? .float : .page)
    }
}

/// Where a chat has no pane beside it, as in the Inbox, the same button opens it with its threads in its project.
struct ThreadsBeside: View {
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        Button {
            nav.openOverview(project, .threads)
        } label: {
            Image(systemName: "sidebar.right")
        }
        .help("Show Threads")
        .accessibilityLabel("Show Threads")
        .accessibilityIdentifier("item-threads")
    }
}

struct BarIcon: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View { Drawn(configuration: configuration) }

    private struct Drawn: View {
        @Environment(\.isEnabled) private var enabled
        @Environment(\.ground) private var ground
        @State private var over = false
        let configuration: Configuration

        var body: some View {
            configuration.label
                .font(.system(size: Kit.pick(17, pad: 17, mac: 15), weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(width: BarLine.side, height: BarLine.side)
                .background(over ? Theme.hover : .clear, in: .circle)
                .contentShape(Circle())
                .background(ground == .float ? Theme.fillRaised : .clear, in: .circle)
                .floats(in: .circle, touch: true)
                .scaleEffect(configuration.isPressed ? 0.94 : 1)
                .animation(configuration.isPressed ? .easeOut(duration: 0.09) : .snap, value: configuration.isPressed)
                .opacity(enabled ? 1 : 0.4)
                .onHover { over = $0 && Kit.pointer }
        }
    }
}
