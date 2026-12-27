#if os(macOS)
    import AppKit
    import SwiftUI

    /// Puts the window's three buttons on the line of the bar's own. AppKit sets them back whenever it lays out the title
    /// bar, so they are moved again right then, before anything is drawn. It also makes one anew now and then, which nothing
    /// tells but the window's next update.
    struct MacLights: NSViewRepresentable {
        func makeNSView(context: Context) -> NSView { Probe() }
        func updateNSView(_ view: NSView, context: Context) {}

        private final class Probe: NSView {
            private static let kinds: [NSWindow.ButtonType] = [.closeButton, .miniaturizeButton, .zoomButton]
            private var tokens: [NSObjectProtocol] = []
            private var known: [NSButton] = []
            private var second = 0.0
            private var spent = 0

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                known = []
                follow()
            }

            private func follow() {
                tokens.forEach(NotificationCenter.default.removeObserver)
                tokens = []
                guard let window else { return }
                known = buttons(of: window)
                for button in known {
                    button.postsFrameChangedNotifications = true
                    listen(NSView.frameDidChangeNotification, of: button) { $0.lower() }
                }
                listen(NSWindow.didUpdateNotification, of: window) { $0.looks() }
                lower()
            }

            private func listen(_ name: Notification.Name, of object: AnyObject, then act: @escaping @MainActor (Probe) -> Void) {
                tokens.append(
                    NotificationCenter.default.addObserver(forName: name, object: object, queue: nil) { [weak self] _ in
                        MainActor.assumeIsolated { if let self { act(self) } }
                    })
            }

            private func looks() {
                guard let window else { return }
                if buttons(of: window) == known { lower() } else { follow() }
            }

            private func buttons(of window: NSWindow) -> [NSButton] { Self.kinds.compactMap { window.standardWindowButton($0) } }

            private func lower() {
                guard let window, !window.styleMask.contains(.fullScreen) else { return }
                for button in buttons(of: window) { lower(button, in: window) }
            }

            private func lower(_ button: NSButton, in window: NSWindow) {
                guard let bar = button.superview else { return }
                let middle = bar.convert(NSPoint(x: 0, y: window.frame.height - OnTheLine.middle), from: nil).y
                let y = middle - button.frame.height / 2
                guard abs(button.frame.minY - y) > 0.25, mayAgain() else { return }
                button.setFrameOrigin(NSPoint(x: button.frame.minX, y: y))
            }

            /// Were AppKit to answer each move with one of its own, the two would never end.
            private func mayAgain() -> Bool {
                let now = Date.timeIntervalSinceReferenceDate
                if now - second > 1 { (second, spent) = (now, 0) }
                spent += 1
                return spent < 1000
            }
        }
    }
#endif
