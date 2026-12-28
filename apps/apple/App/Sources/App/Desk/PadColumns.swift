#if os(iOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    struct PadColumns: View {
        @Environment(Nav.self) private var nav
        @AppStorage("sideWidth") private var sideWide = DeskColumns.pad.sidebar
        @AppStorage("paneWidth") private var base = DeskColumns.pad.pane
        @AppStorage("paneWideWidth") private var wide = DeskColumns.pad.paneWide
        @State private var sideDrag: Double?
        @State private var paneRoom = PaneRoom()
        @State private var main = PageLines(widest: FeedStand.widest)
        @State private var beside = PageLines(widest: .infinity)
        let width: CGFloat

        var body: some View {
            let cols = DeskColumns.pad
            let over = nav.sideShown && nav.tight
            let room = over ? .infinity : cols.sidebarMost(width: Double(width), paneOpen: nav.paneShown)
            let side = CGFloat(cols.sidebar(dragged: sideDrag ?? sideWide, most: room))
            let lead = nav.sideShown && !over ? side : 0
            let most = cols.paneMax(room: Double(width - lead), sidebar: lead > 0)
            let pane = CGFloat(cols.pane(dragged: paneRoom.dragged ?? (nav.paneWide ? wide : base), most: most))
            let slides: Animation? = sideDrag == nil && paneRoom.dragged == nil ? .travel : nil
            let under = nav.paneShown ? pane : 0
            ZStack(alignment: .leading) {
                HStack(spacing: 0) {
                    DeskMain()
                        .environment(\.pageRoom, main.room(width - lead - under, ahead: lead, under: under))
                        .environment(\.barHost, .column)
                        .steady()
                        .overlay(alignment: .leading) { if !nav.sideShown { EdgeDrag { nav.showSide(true) } } }
                    if nav.paneShown {
                        PaneColumn()
                            .environment(\.pageRoom, beside.room(pane - DeskSheet.side))
                            .environment(\.paneRoom, paneRoom)
                            .frame(width: pane)
                            .overlay(alignment: .leading) {
                                ColumnEdge(
                                    side: .leading, width: { Double(pane) }, dragged: $paneRoom.dragged, fits: { cols.pane(dragged: $0, most: most) },
                                    flicked: nav.paneGoesBack ? { nav.back() } : nil, keeps: keep)
                            }
                            .transition(.move(edge: .trailing))
                            .zIndex(1)
                    }
                }
                .overlay(alignment: .topTrailing) { if nav.paneShown || nav.hasPane { StandingToggle() } }
                .padding(.leading, lead)
                .accessibilityHidden(true, isEnabled: over)
                if over {
                    Color.clear.contentShape(Rectangle()).onTapGesture { nav.showSide(false) }.accessibilityHidden(true)
                }
                DeskSidebar()
                    .frame(width: side)
                    .overlay(alignment: .trailing) {
                        ColumnEdge(side: .trailing, width: { Double(side) }, dragged: $sideDrag, fits: { cols.sidebar(dragged: $0, most: room) }) {
                            sideWide = $0 ?? cols.sidebar
                        }
                    }
                    .offset(x: nav.sideShown ? 0 : -side - 40)
                    .accessibilityHidden(true, isEnabled: !nav.sideShown)
            }
            .modifier(FromTheTop())
            .animation(.travel, value: nav.sideShown)
            .animation(.travel, value: nav.paneShown)
            .animation(slides, value: side)
            .animation(slides, value: pane)
            .onChange(of: pane, initial: true) { _, now in paneRoom.width = now }
        }

        private func keep(_ width: Double?) {
            if nav.paneWide { wide = width ?? DeskColumns.pad.paneWide } else { base = width ?? DeskColumns.pad.pane }
        }
    }

    struct FromTheTop: ViewModifier {
        @State private var clock = true

        func body(content: Content) -> some View {
            content
                .environment(\.deskTop, clock ? 30 : 8)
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

        var body: some View {
            PaneToggle()
                .buttonStyle(BarIcon())
                .padding(.trailing, BarLine.panel + BarLine.inset)
                .padding(.top, top + BarLine.inset)
        }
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
