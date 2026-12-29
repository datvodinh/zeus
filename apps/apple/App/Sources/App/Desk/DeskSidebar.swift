import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The list beside the strip of icons: your projects, what waits for you in the Inbox, your agents or your keys. No other place
/// has one.
struct DeskSidebar: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    /// The place whose list you see, until that is out of sight.
    @State private var seen: PhoneTab?

    var body: some View {
        let tab = nav.sideShown ? nav.tab : seen ?? nav.tab
        let other = DeskSide.turns(on: tab)
        // One list shows through the other. A list that slides in has its own rows from the start.
        let turns: AnyTransition = seen == nil ? .identity : .opacity.animation(.place)
        ZStack {
            DeskProjects()
                .animation(seen == nil ? nil : .place) { $0.opacity(other ? 0 : 1) }
                .allowsHitTesting(!other)
                .accessibilityHidden(true, isEnabled: other)
            switch tab {
            case .inbox: InboxColumn().transition(turns)
            case .agents: AgentsColumn().transition(turns)
            case .keys: KeysColumn().transition(turns)
            case .projects, .agenda, .machines, .search: EmptyView()
            }
        }
        .frame(maxHeight: .infinity, alignment: .top)
        // Rows that are new as the list slides in would stand at their last place and not come along with it.
        .geometryGroup()
        .environment(\.ground, .side)
        .region("sidebar")
        .task(id: nav.sideShown ? nav.tab : nil) {
            if !nav.sideShown { try? await Task.sleep(for: .milliseconds(500)) }
            if !Task.isCancelled { seen = nav.sideShown ? nav.tab : nil }
        }
        .keeps(Stores.credentials)
        .task(id: "side") { await client.watching([Streams.inbox, Streams.fleet]) }
        .task(id: model.projects.map(\.id)) { await client.watching(model.projects.map { Streams.chat($0.id) }) }
    }
}

/// How the lists beside the strip are drawn.
enum SideList {
    static let lead: CGFloat = 8
    static var trail: CGFloat { Kit.pick(8, pad: 8, mac: 10) }
    static let between: CGFloat = 2
    static var face: CGFloat { Kit.pick(46, pad: 46, mac: 38) }
    static var gap: CGFloat { Kit.pick(10, pad: 10, mac: 9) }
    static var radius: CGFloat { Kit.now.radius.row + 2 }
    static var row: CGFloat { CGFloat(Kit.pick(68, pad: 68, mac: 56)).grown }

    /// The row of a Mac's title, whose middle is the first icon's.
    static var head: CGFloat { DeskStrip.step + 2 * DeskStrip.under }

    /// How far a list this wide goes to leave a Mac's window, with the line behind it.
    static func away(_ list: CGFloat) -> CGFloat { CGFloat(DeskColumns.mac.strip) + list + Seam.wide }
}

/// A list beside the strip under its title. On an iPad that stands on the line of all bars, whose end is free for the button
/// that hides the projects, and the rows go on under it. On a Mac that line has the window's own buttons, so the title has a
/// row of its own below, in line with the first icon of the strip, and the rows go away softly under that.
struct SideColumn<Rows: View, Buttons: View>: View {
    @Environment(\.deskTop) private var top
    /// None where the title stands still while the list comes and goes (`StandingTitle`).
    let title: String?
    /// The name its place is kept by, for a list that is built again each time (`KeepsScroll`). The projects are always there.
    var keeps: String?
    @ViewBuilder let rows: Rows
    @ViewBuilder let buttons: Buttons

    var body: some View {
        #if os(macOS)
            VStack(spacing: 0) {
                MovesTheWindow().frame(height: BarLine.high)
                head.frame(height: SideList.head)
                list.modifier(SoftHead())
            }
        #else
            list
                .modifier(SoftTop())
                .safeAreaInset(edge: .top, spacing: 0) {
                    head.padding(.top, top)
                        .frame(height: top + BarLine.high, alignment: .top)
                        .background { Color.clear.contentShape(Rectangle()).onTapGesture {}.accessibilityHidden(true) }
                }
        #endif
    }

    private var head: some View {
        HStack(spacing: BarLine.gap) {
            ZStack(alignment: .leading) {
                Color.clear
                if let title { SideTitle(title: title) }
            }
            buttons
        }
        .buttonStyle(BarIcon())
        .frame(height: BarLine.side)
        .padding(.trailing, BarLine.inset + (Kit.pointer ? 0 : BarLine.side + BarLine.gap))
    }

    private var list: some View {
        ScrollView {
            stack
                .padding(.horizontal, Kit.tileEdge)
                .padding(.top, Kit.pick(11, pad: 11, mac: 4))
                .padding(.bottom, 12)
        }
        .scrollIndicators(.never)
        .modifier(KeepsScroll(page: keeps))
        .modifier(TopFade())
    }

    @ViewBuilder private var stack: some View {
        if keeps == nil {
            LazyVStack(spacing: SideList.between) { rows }
        } else {
            VStack(spacing: SideList.between) { rows }.frame(maxWidth: .infinity)
        }
    }
}

extension View {
    /// A row of a stack that knows its whole height (`KeepsScroll`). SwiftUI brings a row into sight for VoiceOver and the like
    /// only out of a lazy stack, so each has one of its own, whose height is that of the row.
    func comesIntoSight() -> some View { LazyVStack(spacing: 0) { self } }
}

/// The rows of a Mac's list end at its title. What goes on above that fades there, and a list at its beginning stands clear.
private struct SoftHead: ViewModifier {
    @State private var under = false

    func body(content: Content) -> some View {
        content
            .onScrollGeometryChange(for: Bool.self) {
                $0.contentOffset.y + $0.contentInsets.top > 1
            } action: { _, now in
                under = now
            }
            .overlay(alignment: .top) {
                LinearGradient(colors: [Theme.panelTop, Theme.panelTop.opacity(0)], startPoint: .top, endPoint: .bottom)
                    .frame(height: 16)
                    .opacity(under ? 1 : 0)
                    .animation(.fade, value: under)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }
    }
}

/// The name of a list, where it stands beside the strip.
struct SideTitle: View {
    let title: String

    var body: some View {
        Text(title)
            .font(.drawn(Kit.pick(20, pad: 20, mac: 17), .semibold))
            .foregroundStyle(Theme.text)
            .lineLimit(1)
            .padding(.leading, Kit.tileEdge + SideList.lead)
            .accessibilityAddTraits(.isHeader)
            .accessibilityIdentifier("side-title")
    }
}

/// The name of a place whose list comes and goes. It stands over the list and does not move with it. Without the list the page has
/// the name in its bar.
struct StandingTitle: View {
    @Environment(\.deskTop) private var top
    @Environment(Nav.self) private var nav

    private var title: String? {
        switch nav.tab {
        case .inbox: "Inbox"
        case .agents: "Agents"
        case .keys: "Keys"
        case .projects, .agenda, .machines, .search: nil
        }
    }

    var body: some View {
        Group { if nav.sideShown, let title { SideTitle(title: title).id(title).transition(.opacity) } }
            .frame(height: Kit.pointer ? SideList.head : BarLine.side)
            .padding(.top, top)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            .allowsHitTesting(false)
    }
}
