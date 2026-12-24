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
                NavigationStack {
                    HStack(spacing: 0) {
                        DeskMain(chat: chat).steady().environment(\.barHost, .column)
                        MacPane(project: chat, most: DeskColumns.mac.paneMax(width: Double(width), sidebar: nav.sideShown ? Double(side) : 0))
                    }
                    .modifier(Opens(shown: nav.paneShown))
                    .animation(.travel, value: nav.paneWide)
                    .steady()
                }
                .steady()
            }
            .navigationSplitViewStyle(.balanced)
            #if DEBUG
                .overlay(alignment: .bottomTrailing) { Drive() }
            #endif
        }
    }

    private struct Opens: ViewModifier {
        let shown: Bool

        @ViewBuilder func body(content: Content) -> some View {
            switch Animation.kind {
            case 1: content.transaction(value: shown) { $0.disablesAnimations = false; $0.animation = .travel }
            case 2, 3: content
            default: content.animation(.travel, value: shown)
            }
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
        @State private var began: Double?
        @State private var leaves = false
        @State private var here = false
        let project: String?
        let most: Double

        var body: some View {
            let shown = nav.paneShown
            let own = Animation.kind == 2 || Animation.kind == 3
            let open = own ? here : shown
            let width = CGFloat(DeskColumns.mac.pane(dragged: nav.paneWide ? wide : base, most: most))
            ZStack {
                if shown || leaves {
                    PaneColumn(project: project)
                        .environment(\.paneRoom, width - 20)
                        .overlay(alignment: .leading) { edge(Double(width)) }
                        .transition(own ? .identity : .move(edge: .trailing))
                }
            }
            .frame(width: width)
            .frame(width: open ? width : 0, alignment: .leading)
            .accessibilityHidden(true, isEnabled: !shown)
            .onChange(of: shown) { if Animation.kind == 2 { withAnimation(.travel) { here = shown } } }
            .task(id: shown) {
                if Animation.kind == 3 { withAnimation(.travel) { here = shown } }
                if !shown { try? await Task.sleep(for: .milliseconds(Int(500 * Animation.slow))) }
                if !Task.isCancelled { leaves = shown }
            }
        }

        private func edge(_ width: Double) -> some View {
            Color.clear
                .frame(width: 8)
                .contentShape(Rectangle())
                .pointerStyle(.columnResize)
                .gesture(
                    DragGesture(minimumDistance: 1, coordinateSpace: .global)
                        .onChanged { drag in
                            let from = began ?? width
                            began = from
                            keep(DeskColumns.mac.pane(dragged: from - Double(drag.translation.width), most: most))
                        }
                        .onEnded { _ in began = nil }
                )
                .onTapGesture(count: 2) { keep(nav.paneWide ? DeskColumns.mac.paneWide : DeskColumns.mac.pane) }
                .offset(x: -4)
                .accessibilityHidden(true)
        }

        private func keep(_ width: Double) {
            if nav.paneWide { wide = width } else { base = width }
        }
    }
#endif
