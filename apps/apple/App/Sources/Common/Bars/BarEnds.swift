import ClientKit
import DesignSystem
import SwiftUI

enum BarHost { case alone, column, cover }

extension EnvironmentValues {
    @Entry var barHost = BarHost.alone
    @Entry var covered = false
}

#if os(macOS)
    struct BarLead<Title: View>: ToolbarContent {
        let side: Bool
        let title: Title

        var body: some ToolbarContent {
            ToolbarItem(placement: .navigation) {
                HStack(spacing: 7) {
                    if side { SideToggle().buttonStyle(BarIcon()) }
                    title
                }
                .offset(x: side ? -7 : 0)
                .modifier(Dims())
            }
            .sharedBackgroundVisibility(.hidden)
        }
    }

    struct BarTail: ToolbarContent {
        let pane: Bool

        var body: some ToolbarContent {
            if pane {
                ToolbarSpacer(.fixed, placement: .primaryAction)
                ToolbarItem(placement: .primaryAction) { PaneToggle().modifier(Dims()) }.sharedBackgroundVisibility(without("bars") ? .hidden : .automatic)
            }
        }
    }
#endif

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
    var on = false
    var glass = false

    func makeBody(configuration: Configuration) -> some View { Drawn(configuration: configuration, on: on, glass: glass) }

    private struct Drawn: View {
        @Environment(\.isEnabled) private var enabled
        @State private var over = false
        let configuration: Configuration
        let on: Bool
        let glass: Bool

        var body: some View {
            let side: CGFloat = Kit.pick(44, pad: 44, mac: 28)
            configuration.label
                .font(.system(size: Kit.pick(17, pad: 16, mac: 13), weight: .semibold))
                .foregroundStyle(over || on ? Theme.text : Theme.text2)
                .frame(width: side, height: side)
                .background(over ? Theme.hover : .clear, in: .circle)
                .contentShape(Circle())
                .modifier(OnGlass(on: glass))
                .scaleEffect(configuration.isPressed ? 0.94 : 1)
                .opacity(enabled ? 1 : 0.4)
                .animation(configuration.isPressed ? .easeOut(duration: 0.09) : .snap, value: configuration.isPressed)
                .onHover { over = $0 && Kit.pointer }
        }
    }

    private struct OnGlass: ViewModifier {
        let on: Bool

        func body(content: Content) -> some View {
            #if os(iOS)
                content.glassEffect(on ? .regular.interactive() : .identity, in: .circle)
            #else
                content
            #endif
        }
    }
}
