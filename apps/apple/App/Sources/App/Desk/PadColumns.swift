#if os(iOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    struct PadColumns: View {
        @Environment(Nav.self) private var nav
        let chat: String?
        let width: CGFloat

        var body: some View {
            let cols = DeskColumns.pad
            let side = CGFloat(cols.sidebar)
            let most = cols.paneMax(width: Double(width), sidebar: nav.sideShown ? cols.sidebar : 0)
            let pane = CGFloat(min(nav.paneWide ? cols.paneWide : cols.pane, most))
            HStack(spacing: 0) {
                DeskSidebar(project: nav.archived ? nil : chat)
                    .frame(width: side)
                    .offset(x: nav.sideShown ? 0 : -side)
                    .frame(width: nav.sideShown ? side : 0, alignment: .leading)
                    .accessibilityHidden(!nav.sideShown)
                    .zIndex(1)
                DeskMain(chat: chat)
                    .environment(\.barHost, .column)
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .overlay(alignment: .leading) { if !nav.sideShown { EdgeDrag { nav.showSide(true) } } }
                if nav.paneShown {
                    PaneColumn(project: chat)
                        .environment(\.paneRoom, pane - 8)
                        .frame(width: pane)
                        .overlay(alignment: .leading) { if nav.paneGoesBack { EdgeDrag { nav.back() } } }
                        .transition(.move(edge: .trailing))
                        .zIndex(2)
                }
            }
            .overlay(alignment: .topTrailing) { if nav.paneShown || nav.hasPane { StandingToggle() } }
            .modifier(FromTheTop())
            .animation(.travel, value: nav.sideShown)
            .animation(.travel, value: nav.paneShown)
            .animation(.travel, value: pane)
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
        @Environment(Nav.self) private var nav

        var body: some View {
            PaneToggle()
                .buttonStyle(BarIcon(on: nav.paneShown, glass: !nav.paneShown))
                .padding(.trailing, 12)
                .padding(.top, nav.paneShown ? top + 4 : top)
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
