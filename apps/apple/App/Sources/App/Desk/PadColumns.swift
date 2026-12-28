#if os(iOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    /// The columns of an iPad. The strip of icons stands still at the window's edge, and the list comes out from under it.
    /// Another place of the app is there at once, with its columns.
    struct PadColumns: View {
        @Environment(Nav.self) private var nav
        @Bindable var widths: DeskWidths
        @State private var main = PageLines(widest: FeedStand.widest)
        @State private var beside = PageLines(widest: .infinity)
        let width: CGFloat

        var body: some View {
            let cols = DeskColumns.pad
            let places = cols.places(in: Double(width), widths.beside(nav))
            let (strip, list, pane) = (CGFloat(places.strip), CGFloat(places.list), CGFloat(places.pane))
            let slides: Animation? = widths.drags ? nil : .travel.inStep
            ZStack(alignment: .leading) {
                HStack(spacing: 0) {
                    DeskMain()
                        .inRoom(main.room(CGFloat(places.page), ahead: CGFloat(places.ahead), under: CGFloat(places.under)))
                        .environment(\.barHost, .column)
                        .steady()
                        .overlay(alignment: .leading) { if nav.sideFolds, !nav.sideShown { EdgeDrag { nav.showSide(true) } } }
                    if nav.paneShown {
                        PaneColumn()
                            .inRoom(beside.room(pane - (nav.paneFloats ? FloatingPane.edge : 0)))
                            .frame(width: pane)
                            .overlay(alignment: .leading) {
                                ColumnEdge(
                                    side: .leading, width: { places.pane }, dragged: $widths.paneDragged,
                                    fits: { cols.pane(dragged: $0, most: cols.paneMost(in: Double(width), list: places.ahead)) },
                                    flicked: nav.paneGoesBack ? { nav.back() } : nil
                                ) { widths.keeps(pane: $0, wide: nav.paneWide) }
                            }
                            .transition(.move(edge: .trailing))
                            .zIndex(1)
                    }
                }
                .overlay(alignment: .topTrailing) { if nav.paneShown || nav.hasPane { StandingToggle() } }
                .padding(.leading, CGFloat(places.lead))
                .accessibilityHidden(true, isEnabled: nav.sideOver)
                if nav.sideOver {
                    Color.clear.contentShape(Rectangle()).onTapGesture { nav.showSide(false) }.accessibilityHidden(true)
                }
                DeskSidebar()
                    .frame(width: list)
                    .background { Theme.panel.ignoresSafeArea() }
                    .overlay(alignment: .trailing) { Seam(.vertical).offset(x: Seam.wide).ignoresSafeArea() }
                    .overlay(alignment: .trailing) {
                        ColumnEdge(
                            side: .trailing, width: { places.list }, dragged: $widths.listDragged,
                            fits: { cols.list(dragged: $0, most: cols.listMost(in: Double(width), paned: nav.paneShown)) }
                        ) { widths.keeps(list: $0) }
                    }
                    .offset(x: nav.sideShown ? strip : -list)
                    .accessibilityHidden(true, isEnabled: !nav.sideShown)
                if nav.tab == .inbox { StandingTitle(title: "Inbox").offset(x: strip) }
                if nav.sideFolds {
                    StandingSide().offset(x: strip + (nav.sideShown ? list - BarLine.listed - BarLine.side : BarLine.inset))
                }
                DeskStrip()
                    .frame(width: strip)
                    .background { Theme.panel.ignoresSafeArea() }
                    .overlay(alignment: .trailing) { Seam(.vertical).offset(x: Seam.wide).ignoresSafeArea() }
            }
            .modifier(FromTheTop())
            .transaction(value: nav.tab) { $0.animation = nil }
            .animation(.travel.inStep, value: nav.sideShown)
            .animation(.travel.inStep, value: nav.paneShown)
            .animation(slides, value: list)
            .animation(slides, value: pane)
            .onChange(of: pane, initial: true) { _, now in widths.paneNow = now }
        }
    }

    struct FromTheTop: ViewModifier {
        @State private var clock = true

        func body(content: Content) -> some View {
            content
                .environment(\.deskTop, clock ? 37 : 16)
                .ignoresSafeArea(.container, edges: .top)
                .background {
                    Color.clear.onGeometryChange(for: Bool.self) {
                        $0.safeAreaInsets.top > 0
                    } action: {
                        clock = $0
                    }
                }
        }
    }

    private struct StandingToggle: View {
        @Environment(\.deskTop) private var top

        var body: some View { PaneToggle().buttonStyle(BarIcon()).padding(.trailing, BarLine.inset).padding(.top, top) }
    }

    /// The button of the projects goes along with the edge of their list. While they are away it stands at the head of the page.
    private struct StandingSide: View {
        @Environment(\.deskTop) private var top

        var body: some View { SideToggle().buttonStyle(BarIcon()).padding(.top, top).frame(maxHeight: .infinity, alignment: .top) }
    }

    private struct EdgeDrag: View {
        let done: () -> Void

        var body: some View {
            Color.clear
                .frame(width: 12)
                .contentShape(Rectangle())
                .gesture(
                    DragGesture(minimumDistance: 12).onEnded { drag in
                        if drag.translation.width > 60, abs(drag.translation.height) < drag.translation.width { done() }
                    }
                )
                .accessibilityHidden(true)
        }
    }
#endif
