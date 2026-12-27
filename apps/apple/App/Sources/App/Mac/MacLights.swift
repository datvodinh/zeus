#if os(macOS)
    import AppKit
    import DesignSystem
    import SwiftUI

    /// Puts the window's three buttons on the line of the bar's own. AppKit sets them back whenever it lays out the title bar,
    /// at each step of the sidebar too, and it does not hear of another place for the one it moves just then. So what is left
    /// is moved in the layout of this view, which comes later in the same pass, before anything is drawn.
    struct MacLights: NSViewRepresentable {
        let edge: SideEdge

        func makeNSView(context: Context) -> NSView { Probe(edge: edge) }
        func updateNSView(_ view: NSView, context: Context) {}

        private final class Probe: NSView {
            private var tokens: [NSObjectProtocol] = []
            private var moves = false
            private let edge: SideEdge

            init(edge: SideEdge) {
                self.edge = edge
                super.init(frame: .zero)
            }

            required init?(coder: NSCoder) { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                tokens.forEach(NotificationCenter.default.removeObserver)
                tokens = buttons.map { button in
                    button.postsFrameChangedNotifications = true
                    return NotificationCenter.default.addObserver(forName: NSView.frameDidChangeNotification, object: button, queue: nil) { [weak self] _ in
                        MainActor.assumeIsolated { self?.answers() }
                    }
                }
                for (name, full) in [(NSWindow.willEnterFullScreenNotification, true), (NSWindow.willExitFullScreenNotification, false)] {
                    tokens.append(
                        NotificationCenter.default.addObserver(forName: name, object: window, queue: nil) { [weak edge] _ in
                            MainActor.assumeIsolated { withAnimation(.travel) { edge?.fullScreen = full } }
                        })
                }
                lower()
            }

            private func answers() {
                guard !moves else { return }
                lower()
                needsLayout = true
            }

            override func layout() {
                super.layout()
                lower()
            }

            private var buttons: [NSButton] {
                [NSWindow.ButtonType.closeButton, .miniaturizeButton, .zoomButton].compactMap { window?.standardWindowButton($0) }
            }

            private func lower() {
                guard !moves, let window, !window.styleMask.contains(.fullScreen) else { return }
                moves = true
                defer { moves = false }
                for button in buttons {
                    guard let bar = button.superview else { continue }
                    let middle = bar.convert(NSPoint(x: 0, y: window.frame.height - DeskTools.middle), from: nil).y
                    let y = middle - button.frame.height / 2
                    if abs(button.frame.minY - y) > 0.25 { button.setFrameOrigin(NSPoint(x: button.frame.minX, y: y)) }
                }
            }
        }
    }
#endif
