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
                if nav.hasPane || nav.paneShown { PaneToggle().modifier(OverThePane()).frame(maxWidth: .infinity, alignment: .trailing) }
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

        func body(content: Content) -> some View { content.offset(x: max(90, edge - BarLine.listed - BarLine.side)) }
    }

    /// A pane that is a column comes and goes under its button, which has the bar's own color behind it, or the words there
    /// would show through. One that floats brings its own color along.
    private struct OverThePane: ViewModifier {
        @Environment(Nav.self) private var nav

        func body(content: Content) -> some View {
            content
                .padding(.trailing, BarLine.inset)
                .frame(height: BarLine.high)
                .background { if !nav.paneFloats { patch } }
        }

        private var patch: some View {
            HStack(spacing: 0) {
                LinearGradient(colors: [Theme.bg.opacity(0), Theme.bg], startPoint: .leading, endPoint: .trailing).frame(width: BarLine.gap)
                Theme.bg
            }
            .padding(.leading, -BarLine.gap)
            .allowsHitTesting(false)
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
