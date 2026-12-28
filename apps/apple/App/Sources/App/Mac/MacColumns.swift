#if os(macOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    struct MacColumns: View {
        @State private var kept = AllKept()
        @State private var cover = MenuBarCover()
        let widths: DeskWidths

        var body: some View {
            NavigationStack { Columned(widths: widths).toolbar { DeskBarCenter() } }
                .windowToolbarFullScreenVisibility(.onHover)
                .background { MacLights(cover: cover).frame(width: 0, height: 0) }
                .modifier(MovesDown(cover: cover))
                .environment(\.kept, kept)
        }
    }

    /// What of the window stands where. The strip of icons and the page do not move: the list and the pane lie over the page,
    /// so what comes or goes there builds nothing in it, and what the page shows goes to its new place in one movement.
    private struct Columned: View {
        @Environment(Nav.self) private var nav
        let widths: DeskWidths
        @State private var window: CGFloat = 1440

        var body: some View {
            InPlaces(widths: widths) {
                MovesTheWindow().layoutValue(key: ColumnPart.self, value: .bar)
                DeskMain()
                    .steady()
                    .environment(\.barHost, .column)
                    .modifier(NotFound())
                    .modifier(BelowTheBar())
                    .layoutValue(key: ColumnPart.self, value: .page)
                MacPane(widths: widths, window: window).layoutValue(key: ColumnPart.self, value: .pane)
                MacSidebar(widths: widths, window: window).layoutValue(key: ColumnPart.self, value: .sheet)
                StandingTitle().layoutValue(key: ColumnPart.self, value: .title)
                MacStrip().layoutValue(key: ColumnPart.self, value: .strip)
                DeskTools(widths: widths, window: window).layoutValue(key: ColumnPart.self, value: .bar)
            }
            .ignoresSafeArea(.container, edges: .top)
            .transaction(value: nav.tab) { $0.animation = nil }
            .animation(.travel.inStep, value: nav.sideBeside)
            .animation(.travel.inStep, value: nav.paneShown)
            .animation(.travel.inStep, value: nav.paneWide)
            .steady()
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                window = $0
            }
        }
    }

    /// The page and the pane have the room of the bar without the toolbar. In full screen macOS lays that over the
    /// page as a window of its own, which would keep every press on the bars, so it comes only for a pointer at the top edge. A
    /// chat whose room changed for a moment as the toolbar went did not stand at its end after that.
    private struct BelowTheBar: ViewModifier {
        func body(content: Content) -> some View { content.safeAreaPadding(.top, BarLine.high) }
    }

    private enum ColumnPart: LayoutValueKey {
        static let defaultValue = Self.page

        case page, pane, sheet, title, strip, bar
    }

    /// Only this is gone through at each step of an edge that is dragged, never the columns themselves.
    private struct InPlaces<Columns: View>: View {
        @Environment(Nav.self) private var nav
        let widths: DeskWidths
        @ViewBuilder let columns: Columns

        var body: some View { Places(beside: widths.beside(nav)) { columns } }
    }

    private struct Places: Layout {
        let beside: DeskBeside

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize { proposal.replacingUnspecifiedDimensions() }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
            let places = DeskColumns.mac.places(in: Double(bounds.width), beside)
            for one in subviews {
                let at = frame(of: one[ColumnPart.self], places, in: bounds.size)
                one.place(at: CGPoint(x: bounds.minX + at.minX, y: bounds.minY + at.minY), proposal: ProposedViewSize(at.size))
            }
        }

        private func frame(of part: ColumnPart, _ places: DeskPlaces, in window: CGSize) -> CGRect {
            let (strip, high) = (CGFloat(places.strip), window.height)
            let (sheet, pane) = (strip + CGFloat(places.list), CGFloat(places.pane))
            return switch part {
            case .page: CGRect(x: strip, y: 0, width: window.width - strip, height: high)
            case .pane: CGRect(x: window.width - CGFloat(places.under), y: 0, width: pane, height: high)
            case .sheet: CGRect(x: beside.listed ? 0 : -SideList.away(CGFloat(places.list)), y: 0, width: sheet, height: high)
            case .title: CGRect(x: strip, y: BarLine.high, width: window.width - strip, height: SideList.head)
            case .strip: CGRect(x: 0, y: 0, width: strip, height: high)
            case .bar: CGRect(x: 0, y: 0, width: window.width, height: BarLine.high)
            }
        }
    }

    /// The gray of the sidebar from the top of the window to its foot, with the list on it. It slides away under the strip.
    private struct MacSidebar: View {
        @Environment(Nav.self) private var nav
        @Bindable var widths: DeskWidths
        let window: CGFloat

        var body: some View {
            DeskSidebar()
                .steady()
                .padding(.leading, CGFloat(DeskColumns.mac.strip))
                .background { Theme.panel }
                .overlay(alignment: .trailing) { Seam(.vertical).offset(x: Seam.wide) }
                .overlay(alignment: .trailing) {
                    ColumnEdge(side: .trailing, width: { places.list }, dragged: $widths.listDragged, fits: fits) { widths.keeps(list: $0) }
                        .allowsHitTesting(nav.sideBeside)
                }
                .accessibilityHidden(true, isEnabled: !nav.sideShown)
        }

        private var places: DeskPlaces { DeskColumns.mac.places(in: Double(window), widths.beside(nav)) }

        private func fits(_ list: Double) -> Double {
            DeskColumns.mac.list(dragged: list, most: DeskColumns.mac.listMost(in: Double(window), paned: nav.paneShown))
        }
    }

    /// The icons stand on the sidebar's gray from the bar down, round at its top and its foot, also when the list is away. The line
    /// around it is there in both.
    private struct MacStrip: View {
        nonisolated private static let corner: CGFloat = 16

        var body: some View {
            DeskStrip()
                .background { Theme.panel.mask { ground.padding(.top, BarLine.high) } }
                .background { Around().stroke(Theme.seam, lineWidth: Seam.wide).padding(.top, BarLine.high).allowsHitTesting(false) }
        }

        private var ground: some Shape { UnevenRoundedRectangle(bottomTrailingRadius: Self.corner, topTrailingRadius: Self.corner, style: .circular) }

        /// Along the top, down and round the lower corner to the window's edge, in the middle of a line just outside of the ground.
        private struct Around: Shape {
            nonisolated func path(in rect: CGRect) -> Path {
                let half = Seam.wide / 2
                let radius = MacStrip.corner + half
                let (top, side, foot) = (rect.minY - half, rect.maxX + half, rect.maxY + half)
                return Path { path in
                    path.move(to: CGPoint(x: rect.minX, y: top))
                    path.addLine(to: CGPoint(x: side - radius, y: top))
                    path.addArc(tangent1End: CGPoint(x: side, y: top), tangent2End: CGPoint(x: side, y: top + radius), radius: radius)
                    path.addLine(to: CGPoint(x: side, y: foot - radius))
                    path.addArc(tangent1End: CGPoint(x: side, y: foot), tangent2End: CGPoint(x: side - radius, y: foot), radius: radius)
                }
            }
        }
    }

    private struct MacPane: View {
        @Environment(Nav.self) private var nav
        @Bindable var widths: DeskWidths
        let window: CGFloat
        @State private var leaves = false

        var body: some View {
            let shown = nav.paneShown
            ZStack {
                if shown || leaves {
                    PaneColumn()
                        .modifier(NotFound())
                        .modifier(BelowTheBar())
                        .overlay(alignment: .leading) {
                            ColumnEdge(side: .leading, width: { Double(widths.paneNow) }, dragged: $widths.paneDragged, fits: fits) {
                                widths.keeps(pane: $0, wide: nav.paneWide)
                            }
                        }
                        .transition(.move(edge: .trailing))
                }
            }
            .steady()
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                widths.paneNow = $0
            }
            .accessibilityHidden(true, isEnabled: !shown)
            .task(id: shown) {
                if !shown { try? await Task.sleep(for: .milliseconds(500)) }
                if !Task.isCancelled { leaves = shown }
            }
        }

        private func fits(_ pane: Double) -> Double {
            let places = DeskColumns.mac.places(in: Double(window), widths.beside(nav))
            return DeskColumns.mac.pane(dragged: pane, most: DeskColumns.mac.paneMost(in: Double(window), list: places.ahead))
        }
    }
#endif
