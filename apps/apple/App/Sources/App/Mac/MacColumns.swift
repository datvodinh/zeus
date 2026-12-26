#if os(macOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    struct MacColumns: View {
        @Environment(Nav.self) private var nav
        let width: CGFloat
        @State private var side = CGFloat(DeskColumns.mac.sidebar)
        @State private var arrived = true

        var body: some View {
            let _ = noted("columns")
            NavigationSplitView(columnVisibility: Binding(get: { nav.sideShown ? .all : .detailOnly }, set: { nav.showSide($0 != .detailOnly) })) {
                DeskSidebar()
                    .steady()
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.width
                    } action: {
                        side = $0
                    }
                    .modifier(SideWidth(on: nav.sideShown))
            } detail: {
                NavigationStack {
                    PageAndPane(most: DeskColumns.mac.paneMax(width: Double(width), sidebar: nav.sideShown ? Double(side) : 0))
                }
                .steady()
            }
            .navigationSplitViewStyle(.balanced)
            .overlay(alignment: .leading) {
                if #available(macOS 27, *) { Seam(at: side).opacity(nav.sideShown && arrived ? 1 : 0) }
            }
            .task(id: nav.sideShown) {
                if nav.sideShown, !arrived { try? await Task.sleep(for: .milliseconds(400)) }
                if !Task.isCancelled { withAnimation(.fade) { arrived = nav.sideShown } }
            }
        }
    }

    private struct Seam: View {
        let at: CGFloat

        var body: some View {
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
        let most: Double

        var body: some View {
            let _ = noted("page-and-pane")
            HStack(spacing: 0) {
                DeskMain().steady().environment(\.barHost, .column)
                MacPane(most: most)
            }
            .animation(.travel, value: nav.paneShown)
            .animation(.travel, value: nav.paneWide)
            .steady()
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
        @State private var threads = KeptPages<MacThread>()
        let most: Double

        var body: some View {
            let _ = noted("mac-pane")
            let shown = nav.paneShown
            let width = CGFloat(DeskColumns.mac.pane(dragged: nav.paneWide ? wide : base, most: most))
            ZStack {
                if shown || leaves {
                    PaneColumn()
                        .environment(\.paneRoom, width - 20)
                        .environment(\.threads, threads)
                        .overlay(alignment: .leading) { edge(Double(width)) }
                        .transition(.move(edge: .trailing))
                }
            }
            .frame(width: width)
            .frame(width: shown ? width : 0, alignment: .leading)
            .accessibilityHidden(true, isEnabled: !shown)
            .task(id: shown) {
                if !shown { try? await Task.sleep(for: .milliseconds(500)) }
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
