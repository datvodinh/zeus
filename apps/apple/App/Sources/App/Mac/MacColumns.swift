#if os(macOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    struct MacColumns: View {
        @Environment(Nav.self) private var nav
        let width: CGFloat
        @State private var side = SideEdge()
        @State private var kept = AllKept()
        @State private var arrived = true

        var body: some View {
            NavigationSplitView(columnVisibility: Binding(get: { nav.sideShown ? .all : .detailOnly }, set: { nav.showSide($0 != .detailOnly) })) {
                DeskSidebar()
                    .steady()
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.width
                    } action: {
                        side.width = $0
                    }
                    .modifier(SideWidth(on: nav.sideShown))
                    .modifier(BarRoom())
            } detail: {
                NavigationStack { PageAndPane(width: width, side: side).modifier(BarRoom()) }.steady()
            }
            .navigationSplitViewStyle(.balanced)
            .windowToolbarFullScreenVisibility(.onHover)
            .background { MacLights(edge: side).frame(width: 0, height: 0) }
            .overlay(alignment: .leading) {
                if #available(macOS 27, *) { Seam(side: side).opacity(nav.sideShown && arrived ? 1 : 0) }
            }
            .overlay(alignment: .top) { DeskTools(edge: side) }
            .modifier(MovesDown(edge: side))
            .task(id: nav.sideShown) {
                if nav.sideShown, !arrived { try? await Task.sleep(for: .milliseconds(400)) }
                if !Task.isCancelled { withAnimation(.fade) { arrived = nav.sideShown } }
            }
            .environment(\.kept, kept)
        }
    }

    /// In full screen macOS lays the toolbar over the page as a window of its own, which would keep every press on the bars.
    /// So it comes only for a pointer at the top edge. The bars have their room without it: a chat whose room changed for a
    /// moment as the toolbar went did not stand at its end after that.
    private struct BarRoom: ViewModifier {
        func body(content: Content) -> some View { content.safeAreaPadding(.top, DeskTools.high).ignoresSafeArea(.container, edges: .top) }
    }

    private struct Seam: View {
        let side: SideEdge

        var body: some View {
            let at = side.width
            ZStack(alignment: .leading) {
                Theme.bg.frame(width: 2).padding(.leading, at - 1)
                SideBack().frame(width: at - SideBack.edge).padding([.leading, .vertical], SideBack.edge)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
            .mask(alignment: .leading) { Rectangle().padding(.leading, at - 1) }
            .ignoresSafeArea()
            .allowsHitTesting(false)
            .accessibilityHidden(true)
        }
    }

    private struct PageAndPane: View {
        @Environment(Nav.self) private var nav
        let width: CGFloat
        let side: SideEdge

        var body: some View {
            Beside(sidebar: nav.sideBeside, window: nav.narrow ? width : nil) {
                DeskMain().steady().environment(\.barHost, .column).modifier(NotFound())
                MacPane(width: width, side: side)
            }
            .animation(.travel.inStep, value: nav.paneShown)
            .animation(.travel.inStep, value: nav.paneWide)
            .steady()
            .environment(\.sideEdge, side)
            .toolbar { DeskBarCenter() }
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                side.room = $0
            }
            .task { await twice() }
        }

        /// Shows and hides the pane by itself, twice in quick order, as impatient hands would.
        private func twice() async {
            guard let after = FeedProbe.twice else { return }
            try? await Task.sleep(for: .seconds(after))
            for gap in [0.15, 0.3, 0.45, 0.6] {
                for _ in 0..<2 {
                    if Task.isCancelled { return }
                    FeedProbe.shared.note("twice after \(gap) from \(nav.paneShown ? "shown" : "hidden")")
                    nav.togglePane()
                    try? await Task.sleep(for: .seconds(gap))
                    nav.togglePane()
                    try? await Task.sleep(for: .seconds(2))
                    nav.togglePane()
                    try? await Task.sleep(for: .seconds(2))
                }
            }
            FeedProbe.shared.writes()
        }
    }

    /// The page and the pane, which takes what it wants of the room that both have. That room is known only as they are laid
    /// out. Asked for before, both were laid out twice for each step of the sidebar's edge.
    private struct Beside: Layout {
        struct Wish: LayoutValueKey, Equatable {
            static let defaultValue = Self(pane: 0, shown: false)

            let pane: Double
            let shown: Bool
        }

        let sidebar: Bool
        /// How wide a narrow window is. A pane there never stands beside the sidebar, which is still leaving as the pane
        /// comes, so it has one width from the start.
        let window: CGFloat?

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize { proposal.replacingUnspecifiedDimensions() }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
            guard let page = subviews.first, let pane = subviews.last else { return }
            let (cols, wish) = (DeskColumns.mac, pane[Wish.self])
            let most = window.map { cols.paneMost(width: Double($0), sidebar: 0) } ?? cols.paneMax(room: Double(bounds.width), sidebar: sidebar)
            let wide = CGFloat(cols.pane(dragged: wish.pane, most: most))
            let edge = bounds.maxX - (wish.shown ? wide : 0)
            page.place(at: bounds.origin, proposal: ProposedViewSize(width: edge - bounds.minX, height: bounds.height))
            pane.place(at: CGPoint(x: edge, y: bounds.minY), proposal: ProposedViewSize(width: wide, height: bounds.height))
        }
    }

    private struct SideWidth: ViewModifier {
        @AppStorage("sideWidth") private var wide = DeskColumns.mac.sidebar
        let on: Bool

        func body(content: Content) -> some View {
            let cols = DeskColumns.mac
            let range = CGFloat(cols.sidebarMin)...CGFloat(cols.sidebarMax)
            content
                .background(MacColumnPin(width: CGFloat(cols.sidebar(dragged: wide)), range: range, on: on) { wide = Double($0) })
                .navigationSplitViewColumnWidth(min: range.lowerBound, ideal: CGFloat(cols.sidebar), max: range.upperBound)
                .toolbar(removing: .sidebarToggle)
        }
    }

    private struct MacPane: View {
        @Environment(Nav.self) private var nav
        @AppStorage("paneWidth") private var base = DeskColumns.mac.pane
        @AppStorage("paneWideWidth") private var wide = DeskColumns.mac.paneWide
        @State private var room = PaneRoom()
        @State private var leaves = false
        let width: CGFloat
        let side: SideEdge

        var body: some View {
            let shown = nav.paneShown
            ZStack {
                if shown || leaves {
                    PaneColumn()
                        .environment(\.paneRoom, room)
                        .modifier(NotFound())
                        .overlay(alignment: .leading) {
                            ColumnEdge(side: .leading, width: { Double(room.width) }, dragged: $room.dragged, fits: fits, keeps: keep)
                        }
                        .transition(.move(edge: .trailing))
                }
            }
            .steady()
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                room.width = $0
            }
            .accessibilityHidden(true, isEnabled: !shown)
            .task(id: shown) {
                if !shown { try? await Task.sleep(for: .milliseconds(500)) }
                if !Task.isCancelled { leaves = shown }
            }
            .layoutValue(key: Beside.Wish.self, value: Beside.Wish(pane: room.dragged ?? (nav.paneWide ? wide : base), shown: shown))
        }

        private func fits(_ pane: Double) -> Double {
            let room = Double(width) - (nav.sideShown ? Double(side.width) : 0)
            return DeskColumns.mac.pane(dragged: pane, most: DeskColumns.mac.paneMax(room: room, sidebar: nav.sideShown))
        }

        private func keep(_ width: Double?) {
            if nav.paneWide { wide = width ?? DeskColumns.mac.paneWide } else { base = width ?? DeskColumns.mac.pane }
        }
    }
#endif
