import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The list beside the strip of icons: your projects, or in the Inbox what waits for you. No other place has one.
struct DeskSidebar: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let inbox = nav.tab == .inbox
        ZStack {
            DeskProjects()
                .opacity(inbox ? 0 : 1)
                .allowsHitTesting(!inbox)
                .accessibilityHidden(true, isEnabled: inbox)
            if inbox { InboxColumn() }
        }
        .frame(maxHeight: .infinity, alignment: .top)
        .environment(\.ground, .side)
        .region("sidebar")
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

    /// The row of a Mac's title, whose middle is the first icon's.
    static var head: CGFloat { DeskStrip.step + 2 * (DeskStrip.under - Seam.wide) }

    /// How far a list this wide goes to leave a Mac's window, with the line behind it.
    static func away(_ list: CGFloat) -> CGFloat { CGFloat(DeskColumns.mac.strip) + list + Seam.wide }
}

/// A list beside the strip under its title. On an iPad that stands on the line of all bars, whose end is free for the button
/// that hides the projects, and the rows go on under it. On a Mac that line has the window's own buttons, so the title has a
/// row of its own below, in line with the first icon of the strip.
struct SideColumn<Rows: View, Buttons: View>: View {
    @Environment(\.deskTop) private var top
    /// None where the title stands still while the list comes and goes (`StandingTitle`).
    let title: String?
    @ViewBuilder let rows: Rows
    @ViewBuilder let buttons: Buttons

    var body: some View {
        #if os(macOS)
            VStack(spacing: 0) {
                MovesTheWindow().frame(height: BarLine.high).padding(.bottom, Seam.wide)
                head.frame(height: SideList.head)
                list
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
        .padding(.trailing, BarLine.listed + (Kit.pointer ? 0 : BarLine.side + BarLine.gap))
    }

    private var list: some View {
        ScrollView {
            LazyVStack(spacing: SideList.between) { rows }
                .padding(.horizontal, Kit.tileEdge)
                .padding(.top, Kit.pick(11, pad: 11, mac: 4))
                .padding(.bottom, 12)
        }
        .scrollIndicators(.never)
        .modifier(TopFade())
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

/// The name of a place whose list comes and goes. It stands over the list and does not move with it.
struct StandingTitle: View {
    @Environment(\.deskTop) private var top
    let title: String

    var body: some View {
        SideTitle(title: title)
            .frame(height: Kit.pointer ? SideList.head : BarLine.side)
            .padding(.top, Kit.pointer ? 0 : top)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            .allowsHitTesting(false)
    }
}
