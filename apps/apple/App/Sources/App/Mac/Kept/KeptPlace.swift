#if os(macOS)
    import AppRules
    import ClientKit
    import DesignSystem
    import SwiftUI

    /// A page that is kept (`KeptPages`), at its place in the window. It goes on under the bars.
    struct KeptPlace<Page: KeptPage>: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        @Environment(\.scenePhase) private var phase
        @Environment(\.online) private var online
        @Environment(\.connecting) private var connecting
        @Environment(\.covered) private var covered
        let pages: KeptPages<Page>
        /// How far below its place a page starts that was not open yet.
        var from: CGFloat = 0
        let page: (Around) -> Page

        var body: some View {
            let beside = Neighbors(side: nav.sideBeside, pane: nav.paneShown, wide: nav.paneWide)
            GeometryReader { room in
                let (top, bottom) = (room.safeAreaInsets.top, room.safeAreaInsets.bottom)
                let around = Around(
                    top: top, bottom: bottom, phase: phase, online: online, connecting: connecting, model: model, client: client, nav: nav)
                KeptRoom(page: page(around), covered: covered, pages: pages, from: from, beside: beside).padding(.top, -top).padding(.bottom, -bottom)
            }
        }
    }

    /// What a kept page needs from the window. Out of it nothing is handed down to the page, so it says all of this itself.
    struct Around: ViewModifier {
        /// How far the window's bars reach over it.
        let top: CGFloat
        let bottom: CGFloat
        let phase: ScenePhase
        let online: Bool
        let connecting: Bool
        let model: AppModel
        let client: Client
        let nav: Nav
        var since = Date()
        var lane: Lane?

        func body(content: Content) -> some View {
            content
                .modifier(InLane(lane: lane))
                .steady()
                .safeAreaPadding(.top, top)
                .safeAreaPadding(.bottom, bottom)
                .modifier(ComesAsOne(since: since))
                .onExitCommand { nav.escape() }
                .environment(\.scenePhase, phase)
                .environment(\.online, online)
                .environment(\.connecting, connecting)
                .environment(model)
                .environment(client)
                .environment(nav)
                .modifier(AppStyle())
        }

        func looks(like other: Self) -> Bool {
            top == other.top && bottom == other.bottom && phase == other.phase && online == other.online && connecting == other.connecting
        }
    }

    private struct KeptRoom<Page: KeptPage>: NSViewRepresentable {
        let page: Page
        /// The same page can stand twice in the pane, and only what shows has it.
        let covered: Bool
        let pages: KeptPages<Page>
        let from: CGFloat
        let beside: Neighbors

        func makeNSView(context: Context) -> Room { Room(widest: Page.widest, goesUnder: Page.goesUnder) }

        func updateNSView(_ room: Room, context: Context) {
            room.covered = covered
            room.goes(beside: beside)
            if covered { pages.clears(room, unless: page.id) } else { pages.shows(page, in: room, from: from) }
        }

        func sizeThatFits(_ proposal: ProposedViewSize, nsView: Room, context: Context) -> CGSize? { proposal.replacingUnspecifiedDimensions() }

        static func dismantleNSView(_ room: Room, coordinator: ()) { room.empties() }
    }

    struct MacChat: KeptPage {
        static let covers = true
        static let widest = FeedStand.widest
        static let goesUnder = true
        let id: String
        var around: Around

        var body: some View { ChatPage(project: id).modifier(TopFade()).modifier(around) }
    }

    /// A thread in the pane.
    struct MacThread: KeptPage {
        static let covers = false
        static let widest = CGFloat.infinity
        static let goesUnder = false
        let id: String
        var around: Around

        var body: some View { ThreadPage(id: id).modifier(InPane()).modifier(around) }
    }

    /// The lists of a project in the pane.
    struct MacOverview: KeptPage {
        static let covers = false
        static let widest = CGFloat.infinity
        static let goesUnder = false
        let id: String
        var around: Around

        var body: some View { OverviewLists(project: id).modifier(InPane()).modifier(around) }
    }

    private struct InPane: ViewModifier {
        func body(content: Content) -> some View {
            content
                .scrollEdgeEffectHidden(true, for: .all)
                .environment(\.barPlace, .pane)
                .environment(\.ground, .pane)
                .environment(\.slim, true)
        }
    }

    /// Everything that is kept. The window makes its columns twice as the app starts, so this stands above them, and the chat
    /// is built once.
    @MainActor
    final class AllKept {
        let chats = KeptPages<MacChat>()
        let threads = KeptPages<MacThread>()
        let overviews = KeptPages<MacOverview>()
    }

    extension EnvironmentValues {
        @Entry var kept: AllKept?
    }
#endif
