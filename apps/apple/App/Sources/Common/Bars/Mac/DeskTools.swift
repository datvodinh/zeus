#if os(macOS)
    import AppKit
    import AppRules
    import DesignSystem
    import SwiftUI

    /// Where the page beside the sidebar begins now. AppKit moves it a step at a time, and what stands at that edge goes along.
    /// Only that reads it: while you drag the edge all else would be drawn again.
    @MainActor
    @Observable
    final class SideEdge {
        var width = CGFloat(DeskColumns.mac.sidebar)
        /// How wide the window is, and what the page and the pane have of it. SwiftUI's own answer to where the page begins is
        /// not brought up to date when AppKit moves the column.
        var window: CGFloat = 0
        var room: CGFloat = 0
        /// How far the menu bar covers the window in full screen.
        var drop: CGFloat = 0

        private var page: CGFloat { room > 0 && window > 0 ? max(0, window - room) : width }

        /// Beside the window's lights, which come back with the menu bar in full screen.
        private let least: CGFloat = 88
        /// The sidebar's button goes along with the sidebar's edge and stops beside the window's lights.
        var toggle: CGFloat { max(least, page - BarLine.inset - BarLine.side) }
        /// How far into the page that button and the gap beside it reach.
        var taken: CGFloat { max(0, toggle + BarLine.side + BarLine.gap - page) }
        /// Search goes before it comes to the lights.
        var search: Double { min(1, max(0, Double((toggle - least) / BarLine.side))) }
    }

    extension EnvironmentValues {
        @Entry var sideEdge: SideEdge?
    }

    /// The buttons that belong to no page: search, the sidebar's and the pane's. Each is there once, over all columns, so
    /// none is taken away and put back as a column comes or goes. In the toolbar AppKit does that, and shows both.
    struct DeskTools: View {
        /// As far down as the window's toolbar reaches.
        static let high: CGFloat = 52
        /// The middle of every button at the top, and of the window's lights.
        static let middle = BarLine.panel + BarLine.inset + BarLine.side / 2

        @Environment(Nav.self) private var nav
        let edge: SideEdge

        var body: some View {
            ZStack(alignment: .topLeading) {
                AtTheEdge(edge: edge)
                if nav.hasPane || nav.paneShown {
                    PaneToggle().frame(maxWidth: .infinity, alignment: .trailing).padding(.trailing, BarLine.panel + BarLine.inset)
                }
            }
            .buttonStyle(BarIcon())
            .padding(.top, BarLine.panel + BarLine.inset)
            .frame(maxWidth: .infinity, alignment: .leading)
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                edge.window = $0
            }
            .ignoresSafeArea()
        }
    }

    private struct AtTheEdge: View {
        @Environment(Nav.self) private var nav
        let edge: SideEdge

        var body: some View {
            ZStack(alignment: .topLeading) {
                SearchButton()
                    .offset(x: edge.toggle - BarLine.gap - BarLine.side)
                    .opacity(edge.search)
                    .allowsHitTesting(nav.sideShown)
                    .accessibilityHidden(true, isEnabled: !nav.sideShown)
                SideToggle(inside: nav.sideShown).offset(x: edge.toggle)
            }
        }
    }

    /// The free part of a bar moves the window, and two presses there do what they do on any title bar. The toolbar has nothing
    /// in it here, so it leaves both to what lies below.
    struct MovesTheWindow: View {
        var body: some View {
            Color.clear
                .contentShape(Rectangle())
                .gesture(WindowDragGesture())
                .allowsWindowActivationEvents(true)
                .simultaneousGesture(TapGesture(count: 2).onEnded { pressedTwice() })
                .accessibilityHidden(true)
        }

        private func pressedTwice() {
            guard let window = NSApp.keyWindow, !window.styleMask.contains(.fullScreen) else { return }
            switch UserDefaults.standard.string(forKey: "AppleActionOnDoubleClick") {
            case "None": break
            case "Minimize": window.performMiniaturize(nil)
            default: window.performZoom(nil)
            }
        }
    }
#endif
