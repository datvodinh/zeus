#if os(macOS)
    import AppKit
    import SwiftUI

    /// Puts the window's three buttons in the middle of the bar. AppKit sets them back whenever it lays out the title bar, and
    /// it does not hear of another place for the one it moves just then. So what is left is moved in the layout of this view,
    /// which comes later in the same pass, before anything is drawn.
    struct MacLights: NSViewRepresentable {
        let cover: MenuBarCover

        func makeNSView(context: Context) -> NSView { Probe(cover) }
        func updateNSView(_ view: NSView, context: Context) {}

        private final class Probe: NSView {
            private var tokens: [NSObjectProtocol] = []
            private var moves = false
            private var asked = 0
            private let full: MacFullScreen

            init(_ cover: MenuBarCover) {
                full = MacFullScreen(cover)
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
                full.watch(window)
                lower()
            }

            /// AppKit ends the app when a window asks for more layouts at once than it has views, and a window with one page has
            /// few. What is left after some of them is done a moment later.
            private func answers() {
                guard !moves else { return }
                lower()
                Try.says("lights window \(window?.windowNumber ?? 0) asked \(asked)")
                guard asked < 4 || Try.off("cap") else { return }
                asked += 1
                needsLayout = true
                guard asked == 1 else { return }
                Task { [weak self] in
                    self?.asked = 0
                    self?.lower()
                }
            }

            override func layout() {
                super.layout()
                Try.says("lights layout window \(window?.windowNumber ?? 0)")
                lower()
            }

            private var buttons: [NSButton] {
                [NSWindow.ButtonType.closeButton, .miniaturizeButton, .zoomButton].compactMap { window?.standardWindowButton($0) }
            }

            private func lower() {
                guard !moves else { return }
                moves = true
                defer {
                    moves = false
                    full.cuts()
                }
                for button in buttons {
                    guard let bar = button.superview, let window = button.window else { continue }
                    let middle = bar.convert(NSPoint(x: 0, y: window.frame.height - BarLine.high / 2), from: nil).y
                    let y = middle - button.frame.height / 2
                    if abs(button.frame.minY - y) > 0.25 { button.setFrameOrigin(NSPoint(x: button.frame.minX, y: y)) }
                }
            }
        }
    }
#endif
