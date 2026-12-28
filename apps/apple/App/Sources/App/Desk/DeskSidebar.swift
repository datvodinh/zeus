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

/// How the lists beside the strip are drawn: the title in line with the names in the rows on a Mac, over them on an iPad.
enum SideList {
    static let lead: CGFloat = 8
    static var trail: CGFloat { Kit.pick(8, pad: 8, mac: 10) }
    static let between: CGFloat = 2
    static var face: CGFloat { Kit.pick(46, pad: 46, mac: 38) }
    static var gap: CGFloat { Kit.pick(10, pad: 10, mac: 9) }
    static var radius: CGFloat { Kit.now.radius.row + 2 }

    /// How far a list this wide goes to leave a Mac's window, with the line behind it.
    static func away(_ list: CGFloat) -> CGFloat { CGFloat(DeskColumns.mac.strip) + list + Seam.wide }
}

/// A list beside the strip under its title, which stands on the line of all bars. On an iPad the rows go on under it. The end
/// of that line is free for the button that hides the projects.
struct SideColumn<Rows: View, Buttons: View>: View {
    @Environment(\.deskTop) private var top
    let title: String
    @ViewBuilder let rows: Rows
    @ViewBuilder let buttons: Buttons

    var body: some View {
        #if os(macOS)
            VStack(spacing: 0) {
                head.modifier(PassesTheLights()).frame(height: BarLine.high).background { MovesTheWindow() }.padding(.bottom, Seam.wide)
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
            Text(title)
                .font(Kit.pointer ? .role(.name) : .drawn(20, .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: .leading)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("side-title")
            buttons
        }
        .buttonStyle(BarIcon())
        .frame(height: BarLine.side)
        .padding(.leading, Kit.pointer ? Kit.tileEdge + SideList.lead + SideList.face + SideList.gap : 16)
        .padding(.trailing, BarLine.listed + BarLine.side + BarLine.gap)
    }

    private var list: some View {
        ScrollView {
            LazyVStack(spacing: SideList.between) { rows }
                .padding(.horizontal, Kit.tileEdge)
                .padding(.top, Kit.pick(11, pad: 11, mac: 7))
                .padding(.bottom, 12)
        }
        .scrollIndicators(.never)
        .modifier(TopFade())
    }
}

#if os(macOS)
    /// As the list goes away, what stands in its bar ends at the window's own buttons and never shows between them.
    private struct PassesTheLights: ViewModifier {
        @Environment(Nav.self) private var nav

        func body(content: Content) -> some View { content.clipShape(BehindTheLights(away: nav.sideBeside ? 0 : 1)) }
    }

    private struct BehindTheLights: Shape {
        private static let lights: CGFloat = 84
        /// How much of its way the list has gone.
        var away: CGFloat

        var animatableData: CGFloat {
            get { away }
            set { away = newValue }
        }

        func path(in rect: CGRect) -> Path {
            let from = Self.lights - CGFloat(DeskColumns.mac.strip) + away * SideList.away(rect.width)
            return Path(CGRect(x: rect.minX + from, y: rect.minY, width: max(0, rect.width - from), height: rect.height))
        }
    }
#endif
