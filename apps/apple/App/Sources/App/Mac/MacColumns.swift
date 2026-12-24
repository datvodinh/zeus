#if os(macOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    struct MacColumns: View {
        @Environment(Nav.self) private var nav
        let chat: String?
        let width: CGFloat
        @State private var side = CGFloat(DeskColumns.mac.sidebar)

        var body: some View {
            NavigationSplitView(columnVisibility: Binding(get: { nav.sideShown ? .all : .detailOnly }, set: { nav.showSide($0 != .detailOnly) })) {
                DeskSidebar(project: nav.archived ? nil : chat)
                    .steady()
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.width
                    } action: {
                        side = $0
                    }
                    .modifier(SideWidth(on: nav.sideShown))
            } detail: {
                NavigationStack { DeskMain(chat: chat).steady().environment(\.barHost, .column) }
                    .steady()
                    .inspector(isPresented: Binding(get: { nav.paneShown }, set: { nav.pane = $0 })) {
                        PaneColumn(project: chat)
                            .steady()
                            .modifier(PaneWidth(most: DeskColumns.mac.paneMax(width: Double(width), sidebar: nav.sideShown ? Double(side) : 0)))
                    }
            }
            .navigationSplitViewStyle(.balanced)
        }
    }

    private struct SideWidth: ViewModifier {
        @AppStorage("sideWidth") private var wide = DeskColumns.mac.sidebar
        let on: Bool

        func body(content: Content) -> some View {
            let cols = DeskColumns.mac
            let range = CGFloat(cols.sidebarMin)...CGFloat(cols.sidebarMax)
            content
                .background(MacColumnPin(width: CGFloat(cols.sidebar(dragged: wide)), range: range, on: on, key: "side") { wide = Double($0) })
                .navigationSplitViewColumnWidth(min: range.lowerBound, ideal: CGFloat(cols.sidebar), max: range.upperBound)
                .toolbar(removing: .sidebarToggle)
        }
    }

    private struct PaneWidth: ViewModifier {
        @Environment(Nav.self) private var nav
        @AppStorage("paneWidth") private var base = DeskColumns.mac.pane
        @AppStorage("paneWideWidth") private var wide = DeskColumns.mac.paneWide
        let most: Double

        func body(content: Content) -> some View {
            let range = CGFloat(DeskColumns.mac.paneMin)...CGFloat(most)
            let width = min(max(CGFloat(nav.paneWide ? wide : base), range.lowerBound), range.upperBound)
            content
                .background(
                    MacColumnPin(width: width, range: range, on: nav.paneShown, key: nav.paneWide ? "wide" : "base") { now in
                        if nav.paneWide { wide = Double(now) } else { base = Double(now) }
                    }
                )
                .inspectorColumnWidth(min: range.lowerBound, ideal: width, max: range.upperBound)
                .environment(\.paneRoom, width - 20)
        }
    }
#endif
