import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

/// The places of the app, and you at the foot. They stand at the edge of the window in every state, on a strip as wide as
/// they are.
struct DeskStrip: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.deskTop) private var top

    /// From one icon to the next.
    static var step: CGFloat { Kit.pick(50, pad: 50, mac: 44) }
    /// From a Mac's bar to the first of them.
    static let under: CGFloat = 3
    private static let order: [PhoneTab] = [.projects, .inbox, .agenda, .machines, .agents, .keys]

    var body: some View {
        VStack(spacing: 0) {
            head
            places
            Spacer(minLength: 0)
            me
        }
        .padding(.bottom, 8 + StripGround.gap)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
        .ignoresSafeArea(edges: .bottom)
        .environment(\.ground, .side)
        .modifier(DeskSidebarKeys(over: .places))
        .region("places")
    }

    private var places: some View {
        VStack(spacing: 0) {
            place("tab-chats", "Projects", on: nav.tab == .projects, id: "side-chats") { nav.selectProjects() }
            place("tab-inbox", "Inbox", on: nav.tab == .inbox, count: client.inbox().waiting, id: "side-inbox") { nav.select(.inbox) }
            place("tab-calendar", "Agenda", on: nav.tab == .agenda, id: "side-schedules") { nav.select(.agenda) }
            place("tab-monitor", "Machines", on: nav.tab == .machines, id: "side-machines") { nav.select(.machines) }
            place("tab-agents", "Agents", on: nav.tab == .agents, id: "side-agents") { nav.select(.agents) }
            place("tab-keys", "Keys", on: nav.tab == .keys, id: "side-keys") { nav.select(.credentials) }
        }
        .background(alignment: .top) { mark }
    }

    /// Behind the icon of the place you are in. It is there once, and goes from one icon to the next.
    @ViewBuilder private var mark: some View {
        if let at = Self.order.firstIndex(of: nav.tab) {
            StripTile(fill: Theme.lens)
                .frame(height: Self.step)
                .offset(y: CGFloat(at) * Self.step)
                .animation(Animation.placeMoves, value: at)
                .accessibilityHidden(true)
        }
    }

    private var head: some View {
        Color.clear.frame(height: Kit.pointer ? BarLine.high + Self.under : top + (BarLine.side - Self.step) / 2)
    }

    private func place(_ icon: String, _ name: String, on: Bool, count: Int = 0, id: String, opens: @escaping () -> Void) -> some View {
        Button(action: opens) {
            PlaceIcon(name: icon).overlay(alignment: .topLeading) { if count > 0 { waiting(count) } }
        }
        .buttonStyle(StripPress(on: on, opens: opens))
        .help(name)
        .accessibilityLabel(name)
        .accessibilityValue(count > 0 ? "\(count) waiting" : "")
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier(id)
    }

    /// Up right of its icon, in a ring of the strip's own gray.
    private func waiting(_ count: Int) -> some View {
        let ring: CGFloat = 2.5
        return Badge(count)
            .fixedSize()
            .padding(ring)
            .background(Theme.panelTop, in: .capsule)
            .offset(x: Kit.pick(12, pad: 12, mac: 11) - ring, y: Kit.pick(-11, pad: -11, mac: -9) - ring)
            .accessibilityIdentifier("inbox-badge")
    }

    private var me: some View {
        let name = [model.authState?.name, model.authState?.email].compactMap { $0 }.first { !$0.isEmpty } ?? "You"
        return Button {
            nav.account = true
        } label: {
            Face(size: Kit.pick(34, pad: 34, mac: 28)).modifier(GateSeat(gate: nav.gate))
        }
        .buttonStyle(StripPress())
        .help("\(name), Settings (\u{2318},)")
        .accessibilityLabel("\(name), settings")
        .accessibilityIdentifier("side-account")
    }
}

private struct StripTile: View {
    let fill: Color

    var body: some View {
        let side: CGFloat = Kit.pick(42, pad: 42, mac: 34)
        Theme.rounded(Kit.pick(13, pad: 13, mac: 10)).fill(fill).frame(width: side, height: side)
    }
}

/// With a pointer a place opens as you press it, like in every sidebar on a Mac.
private struct StripPress: ButtonStyle {
    var on = false
    var opens: (() -> Void)?

    func makeBody(configuration: Configuration) -> some View {
        Drawn(configuration: configuration, on: on).onChange(of: configuration.isPressed) { _, down in if down, Kit.pointer { opens?() } }
    }

    private struct Drawn: View {
        @State private var over = false
        let configuration: Configuration
        let on: Bool

        var body: some View {
            configuration.label
                .foregroundStyle(on ? Theme.text : Theme.text2)
                .frame(maxWidth: .infinity)
                .frame(height: DeskStrip.step)
                .background { StripTile(fill: on ? .clear : configuration.isPressed ? Theme.down : over ? Theme.hover : .clear) }
                .contentShape(Rectangle())
                .onHover { over = $0 && Kit.pointer }
                .animation(.easeOut(duration: 0.12), value: over)
        }
    }
}
