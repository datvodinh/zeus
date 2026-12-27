#if os(macOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    /// The sidebar's width now. Only what stands beside its edge reads it: while you drag it all else would be drawn again.
    @MainActor
    @Observable
    private final class Side {
        var width = CGFloat(DeskColumns.mac.sidebar)
    }

    struct MacColumns: View {
        @Environment(Nav.self) private var nav
        let width: CGFloat
        @State private var side = Side()
        @State private var arrived = true
        @State private var chats = KeptPages<MacChat>()
        @State private var threads = KeptPages<MacThread>()
        @State private var overviews = KeptPages<MacOverview>()

        var body: some View {
            let _ = noted("columns")
            NavigationSplitView(columnVisibility: Binding(get: { nav.sideShown ? .all : .detailOnly }, set: { nav.showSide($0 != .detailOnly) })) {
                DeskSidebar()
                    .steady()
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.width
                    } action: {
                        side.width = $0
                    }
                    .modifier(SideWidth(on: nav.sideShown))
            } detail: {
                if without("nostack") {
                    PageAndPane(width: width, side: side).steady()
                } else {
                    NavigationStack { PageAndPane(width: width, side: side) }.steady()
                }
            }
            .environment(\.chats, without("twice") ? nil : chats)
            .environment(\.threads, without("twice") ? nil : threads)
            .environment(\.overviews, without("twice") ? nil : overviews)
            .navigationSplitViewStyle(.balanced)
            .overlay(alignment: .leading) {
                if #available(macOS 27, *) { Seam(side: side).opacity(nav.sideShown && arrived ? 1 : 0) }
            }
            .task(id: nav.sideShown) {
                if nav.sideShown, !arrived { try? await Task.sleep(for: .milliseconds(400)) }
                if !Task.isCancelled { withAnimation(.fade) { arrived = nav.sideShown } }
            }
        }
    }

    private struct Seam: View {
        let side: Side

        var body: some View {
            let _ = noted("seam")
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
        let side: Side

        var body: some View {
            let _ = noted("page-and-pane")
            Beside(sidebar: nav.sideShown) {
                DeskMain().steady().environment(\.barHost, .column).modifier(NotFound())
                MacPane(width: width, side: side)
            }
            .animation(.travel, value: nav.paneShown)
            .animation(.travel, value: nav.paneWide)
            .steady()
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

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize { proposal.replacingUnspecifiedDimensions() }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
            guard let page = subviews.first, let pane = subviews.last else { return }
            let (cols, wish) = (DeskColumns.mac, pane[Wish.self])
            let wide = CGFloat(cols.pane(dragged: wish.pane, most: cols.paneMax(room: Double(bounds.width), sidebar: sidebar)))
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
        @Environment(\.threads) private var threadsAbove
        @Environment(\.overviews) private var overviewsAbove
        @State private var threads = KeptPages<MacThread>()
        @State private var overviews = KeptPages<MacOverview>()
        let width: CGFloat
        let side: Side

        var body: some View {
            let _ = noted("mac-pane")
            let shown = nav.paneShown
            ZStack {
                if shown || leaves {
                    PaneColumn()
                        .environment(\.paneRoom, room)
                        .environment(\.threads, threadsAbove ?? threads)
                        .environment(\.overviews, overviewsAbove ?? overviews)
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
            .onChange(of: Edges.shared.moves) { _, moves in room.stood = moves && nav.tab == .projects ? room.width : nil }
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
