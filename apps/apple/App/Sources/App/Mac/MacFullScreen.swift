#if os(macOS)
    import AppKit
    import DesignSystem
    import SwiftUI

    /// How far the menu bar covers the window in full screen.
    @MainActor
    @Observable
    final class MenuBarCover {
        fileprivate(set) var drop: CGFloat = 0
    }

    /// In full screen the window's lights come with the menu bar, on a band of their own that macOS lays over the page as a
    /// window as high as the toolbar. The bars lie under it (`DeskBar`), so only the lights of the band are drawn, a press beside
    /// them goes on to the page, and the page moves down as far as the menu bar covers it.
    @MainActor
    final class MacFullScreen {
        private let cover: MenuBarCover
        private weak var window: NSWindow?
        private var tokens: [NSObjectProtocol] = []
        private var presses: Any?
        private var cut: CAShapeLayer?

        init(_ cover: MenuBarCover) { self.cover = cover }

        func watch(_ window: NSWindow?) {
            tokens.forEach(NotificationCenter.default.removeObserver)
            tokens = []
            ends()
            self.window = window
            guard let window else { return }
            hears(NSWindow.didEnterFullScreenNotification, window) { $0.begins() }
            hears(NSWindow.willExitFullScreenNotification, window) { $0.ends() }
            if window.styleMask.contains(.fullScreen) { begins() }
        }

        private func hears(_ name: Notification.Name, _ window: NSWindow, _ then: @escaping @MainActor (MacFullScreen) -> Void) {
            tokens.append(
                NotificationCenter.default.addObserver(forName: name, object: window, queue: nil) { [weak self] _ in
                    MainActor.assumeIsolated { self.map(then) }
                })
        }

        private var lights: [NSButton] {
            [NSWindow.ButtonType.closeButton, .miniaturizeButton, .zoomButton].compactMap { window?.standardWindowButton($0) }
        }

        private var band: NSWindow? { lights.first?.window.flatMap { $0 === window ? nil : $0 } }

        private func begins() {
            guard presses == nil, let band else { return }
            hears(NSWindow.didMoveNotification, band) { $0.follows() }
            presses = NSEvent.addLocalMonitorForEvents(matching: [.leftMouseDown, .leftMouseDragged, .leftMouseUp]) { [weak self] event in
                MainActor.assumeIsolated { self?.hands(event) ?? true } ? event : nil
            }
            follows()
        }

        private func ends() {
            if let presses { NSEvent.removeMonitor(presses) }
            presses = nil
            tokens.dropFirst(2).forEach(NotificationCenter.default.removeObserver)
            tokens = Array(tokens.prefix(2))
            band?.contentView?.superview?.layer?.mask = nil
            cut = nil
            cover.drop = 0
        }

        /// Some part of the band paints a ground, and says neither which nor how to leave it out. So of the whole band only the
        /// lights are drawn.
        func cuts() {
            guard presses != nil, let all = band?.contentView?.superview, let layer = all.layer else { return }
            let path = CGMutablePath()
            for light in lights { path.addEllipse(in: light.convert(light.bounds, to: all).insetBy(dx: -1, dy: -1)) }
            let mask = cut ?? CAShapeLayer()
            guard layer.mask !== mask || mask.path != path else { return }
            CATransaction.begin()
            CATransaction.setDisableActions(true)
            mask.path = path
            layer.mask = mask
            CATransaction.commit()
            cut = mask
        }

        private func follows() {
            guard let window, let band else { return }
            cuts()
            let drop = band.frame.minY < window.frame.maxY ? max(0, window.frame.maxY - band.frame.maxY) : 0
            if cover.drop != drop { withAnimation(.travel) { cover.drop = drop } }
        }

        /// Whether the band keeps this event itself.
        private func hands(_ event: NSEvent) -> Bool {
            guard let window, let band, event.window === band else { return true }
            let at = event.locationInWindow
            if lights.contains(where: { $0.convert($0.bounds, to: nil).insetBy(dx: -4, dy: -4).contains(at) }) { return true }
            let there = NSEvent.mouseEvent(
                with: event.type, location: window.convertPoint(fromScreen: band.convertPoint(toScreen: at)), modifierFlags: event.modifierFlags,
                timestamp: event.timestamp, windowNumber: window.windowNumber, context: nil, eventNumber: event.eventNumber,
                clickCount: event.clickCount, pressure: event.pressure)
            guard let there else { return true }
            window.sendEvent(there)
            return false
        }
    }

    /// The columns under the menu bar of a full screen.
    struct MovesDown: ViewModifier {
        let cover: MenuBarCover

        func body(content: Content) -> some View { content.offset(y: cover.drop) }
    }
#endif
