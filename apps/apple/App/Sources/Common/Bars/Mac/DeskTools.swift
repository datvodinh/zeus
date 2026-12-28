#if os(macOS)
    import AppKit
    import AppRules
    import DesignSystem
    import SwiftUI

    /// The buttons that belong to no page: the one of the projects and the pane's. Each is there once, over all columns, so none
    /// is taken away and put back as a column comes or goes.
    struct DeskTools: View {
        @Environment(Nav.self) private var nav
        let widths: DeskWidths
        let window: CGFloat

        var body: some View {
            let places = DeskColumns.mac.places(in: Double(window), widths.beside(nav))
            ZStack(alignment: .leading) {
                if nav.sideFolds { SideToggle().modifier(AtTheEdge(edge: nav.sideBeside ? CGFloat(places.lead) : 0)) }
                if nav.hasPane || nav.paneShown { PaneToggle().padding(.trailing, BarLine.inset).frame(maxWidth: .infinity, alignment: .trailing) }
            }
            .buttonStyle(BarIcon())
            .frame(maxWidth: .infinity, minHeight: BarLine.high, maxHeight: BarLine.high, alignment: .leading)
        }
    }

    /// The button of the projects goes along with the edge of their list and stops beside the window's own three, which come
    /// back with the menu bar in full screen.
    private struct AtTheEdge: ViewModifier, Animatable {
        var edge: CGFloat

        nonisolated var animatableData: CGFloat {
            get { edge }
            set { edge = newValue }
        }

        func body(content: Content) -> some View { content.offset(x: max(90, edge - BarLine.inset - BarLine.side)) }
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
