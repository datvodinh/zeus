#if os(macOS)
    import AppKit
    import AppRules

    /// Stands between the app and `NSCursor.set`. AppKit and SwiftUI set the pointer for every step of a page under it, and
    /// with pointer colors of your own macOS 27 draws its picture anew each time, which takes more than half a frame.
    @MainActor
    enum MacPointer {
        private static var rest = PointerRest<NSCursor, CGPoint>()
        private static var waits: Task<Void, Never>?
        private static var now: Double { ProcessInfo.processInfo.systemUptime }

        static func rests() {
            guard let set = class_getInstanceMethod(NSCursor.self, #selector(NSCursor.set)),
                let ours = class_getInstanceMethod(NSCursor.self, #selector(NSCursor.setIfNew))
            else { return }
            method_exchangeImplementations(set, ours)
            let center = NotificationCenter.default
            center.addObserver(forName: NSScrollView.didLiveScrollNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated { moved() }
            }
            center.addObserver(forName: NSApplication.didBecomeActiveNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated { rest.forgets() }
            }
            NSEvent.addLocalMonitorForEvents(matching: [.leftMouseDown, .rightMouseDown, .otherMouseDown, .scrollWheel]) { event in
                MainActor.assumeIsolated { if event.type != .scrollWheel || event.phase == .began { finds(in: event.window) } }
                return event
            }
        }

        /// A press or a new swipe has to find what lies under the pointer, also on a page that still moves.
        private static func finds(in window: NSWindow?) {
            guard let quiet = Quiet.now else { return }
            quiet.moves(false)
            window?.contentView?.layoutSubtreeIfNeeded()
        }

        fileprivate static func draws(_ pointer: NSCursor) -> Bool { rest.draws(pointer, at: NSEvent.mouseLocation, now: now) }

        private static func moved() {
            rest.moved(now: now)
            guard waits == nil else { return }
            waits = Task {
                repeat {
                    while moves { try? await Task.sleep(for: .seconds(max(0.03, rest.left(now: now)))) }
                    looksAgain()
                    try? await Task.sleep(for: .milliseconds(40))
                } while moves
                waits = nil
                rest.rested()?.set()
            }
        }

        /// Whether a page moves, or did just now.
        static var moves: Bool { rest.left(now: now) > 0 || Quiet.now != nil }

        /// What lies under the pointer is about to change, and the page and the pointer rest.
        static func looksSoon() {
            Task {
                try? await Task.sleep(for: .milliseconds(60))
                if !moves { looksAgain() }
            }
        }

        /// AppKit is one step behind with what lies under a pointer that rests while the page moves. It looks again when
        /// the pointer moves, also by nothing.
        private static func looksAgain() {
            let number = NSWindow.windowNumber(at: NSEvent.mouseLocation, belowWindowWithWindowNumber: 0)
            guard let window = NSApp.window(withWindowNumber: number),
                let moves = NSEvent.mouseEvent(
                    with: .mouseMoved, location: window.mouseLocationOutsideOfEventStream, modifierFlags: NSEvent.modifierFlags, timestamp: now,
                    windowNumber: number, context: nil, eventNumber: 0, clickCount: 0, pressure: 0)
            else { return }
            NSApp.postEvent(moves, atStart: false)
        }
    }

    extension NSCursor {
        /// Changes places with `set`: the call to itself in here is AppKit's own.
        @objc fileprivate func setIfNew() {
            nonisolated(unsafe) let pointer = self
            if Thread.isMainThread, !MainActor.assumeIsolated({ MacPointer.draws(pointer) }) { return }
            setIfNew()
        }
    }
#endif
