import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The list beside the strip of icons: your projects, or in the Inbox what waits for you.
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
            if inbox { InboxColumn().transition(.opacity) }
        }
        .animation(.settle, value: inbox)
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
}

/// A list beside the strip under its title, which stands on the line of all bars. On an iPad the rows go on under it.
struct SideColumn<Rows: View, Buttons: View>: View {
    @Environment(\.deskTop) private var top
    let title: String
    @ViewBuilder let rows: Rows
    @ViewBuilder let buttons: Buttons

    var body: some View {
        #if os(macOS)
            VStack(spacing: 0) {
                head.frame(height: BarLine.high).background { MovesTheWindow() }.padding(.bottom, Seam.wide)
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
        .padding(.trailing, Kit.pointer ? BarLine.listed + BarLine.side + BarLine.gap : BarLine.inset)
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
