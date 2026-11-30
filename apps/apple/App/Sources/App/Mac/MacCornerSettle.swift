#if os(macOS)
    import AppKit
    import QuartzCore
    import DesignSystem
    import SwiftUI

    /// Settles its window in the nearest corner of the display once a drag ends (mac-spec, The live screen: picture in
    /// picture). It watches the window move, waits for the mouse button to come up, then slides the window 25 in from
    /// that corner's edges.
    struct MacCornerSettle: NSViewRepresentable {
        func makeNSView(context: Context) -> NSView { Probe() }
        func updateNSView(_ view: NSView, context: Context) {}

        private final class Probe: NSView {
            private var token: NSObjectProtocol?
            private var settling = false

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                if let token { NotificationCenter.default.removeObserver(token) }
                token = nil
                guard let window else { return }
                token = NotificationCenter.default.addObserver(forName: NSWindow.didMoveNotification, object: window, queue: .main) { [weak self] _ in
                    MainActor.assumeIsolated { self?.moved() }
                }
            }

            private func moved() {
                guard !settling else { return }
                NSObject.cancelPreviousPerformRequests(withTarget: self, selector: #selector(settle), object: nil)
                perform(#selector(settle), with: nil, afterDelay: 0.15)
            }

            @objc private func settle() {
                guard let window, let area = window.screen?.visibleFrame else { return }
                if NSEvent.pressedMouseButtons != 0 {
                    moved()
                    return
                }
                let frame = window.frame
                let inset: CGFloat = 25
                let x = frame.midX < area.midX ? area.minX + inset : area.maxX - frame.width - inset
                let y = frame.midY < area.midY ? area.minY + inset : area.maxY - frame.height - inset
                let target = NSRect(x: x, y: y, width: frame.width, height: frame.height)
                guard abs(target.minX - frame.minX) > 0.5 || abs(target.minY - frame.minY) > 0.5 else { return }
                settling = true
                NSAnimationContext.runAnimationGroup { context in
                    context.duration = 0.3
                    context.timingFunction = CAMediaTimingFunction(name: .easeOut)
                    window.animator().setFrame(target, display: true)
                } completionHandler: { [weak self] in
                    MainActor.assumeIsolated { self?.settling = false }
                }
            }
        }
    }
#endif
