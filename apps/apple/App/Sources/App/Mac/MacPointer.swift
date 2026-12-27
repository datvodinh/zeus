#if os(macOS)
    import AppKit
    import AppRules

    /// Stands between the app and `NSCursor.set`. AppKit and SwiftUI set the pointer for every step of a page under it, and
    /// with pointer colors of your own macOS 27 draws its picture anew each time, which takes more than half a frame.
    @MainActor
    enum MacPointer {
        private static var rest = PointerRest<NSCursor, CGPoint>()
        private static var waiting: Task<Void, Never>?
        private static var now: Double { ProcessInfo.processInfo.systemUptime }

        static func rests() {
            guard let set = class_getInstanceMethod(NSCursor.self, #selector(NSCursor.set)),
                let ours = class_getInstanceMethod(NSCursor.self, #selector(NSCursor.setIfNew))
            else { return }
            method_exchangeImplementations(set, ours)
            let center = NotificationCenter.default
            center.addObserver(forName: NSScrollView.didLiveScrollNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated {
                    rest.moved(now: now)
                    waits()
                }
            }
            center.addObserver(forName: NSScrollView.didEndLiveScrollNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated {
                    rest.stopped(now: now)
                    waits(anew: true)
                }
            }
            center.addObserver(forName: NSApplication.didBecomeActiveNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated { rest.forgets() }
            }
            NSEvent.addLocalMonitorForEvents(matching: [.leftMouseDown, .rightMouseDown, .otherMouseDown, .scrollWheel]) { event in
                MainActor.assumeIsolated {
                    let wheel = event.type == .scrollWheel
                    if !wheel || event.phase == .began { finds(for: event) }
                    if !wheel { Pointed.presses() }
                }
                return event
            }
        }

        /// A press or a new swipe has to find what lies under the pointer, also on a page that still moves. A press may be
        /// the first of a drag over words, which can be selected only once the pointer has met them, and after you typed no
        /// move may have said so: the first one only shows the pointer again.
        private static func finds(for event: NSEvent) {
            guard moves || event.type == .leftMouseDown && !without("before"), let window = event.window else { return }
            Quiet.now?.moves(false)
            window.contentView?.layoutSubtreeIfNeeded()
            guard event.type == .leftMouseDown, let look = look(in: window, at: event.locationInWindow) else { return }
            let began = MacTrial.now
            Pointed.pressed = true
            NSApp.sendEvent(look)
            window.contentView?.layoutSubtreeIfNeeded()
            Pointed.pressed = false
            MacFocus.says(String(format: "looked before the press, took %.1f ms", MacTrial.now - began))
        }

        fileprivate static func draws(_ pointer: NSCursor) -> Bool {
            let draws = rest.draws(pointer, at: NSEvent.mouseLocation, down: NSEvent.pressedMouseButtons != 0, now: now)
            MacTrial.note(draws ? "pointer-draws" : "pointer-keeps")
            MacTrial.line(String(format: "P %.1f ", MacTrial.now) + (draws ? "draws " : "keeps ") + name(pointer))
            return draws
        }

        private static func name(_ pointer: NSCursor) -> String {
            let known: [(NSCursor, String)] = [(.arrow, "arrow"), (.iBeam, "text"), (.pointingHand, "hand")]
            return known.first { $0.0 == pointer }?.1 ?? "other \(UInt(bitPattern: ObjectIdentifier(pointer).hashValue) % 9973)"
        }

        /// Whether a page moves, or did just now.
        static var moves: Bool { rest.left(now: now) > 0 || Quiet.now != nil }

        /// What lies under the pointer is another thing in a moment.
        static func changes() {
            rest.changes(now: now)
            waits(anew: true)
        }

        private static func waits(anew: Bool = false) {
            if anew { waiting?.cancel() }
            guard anew || waiting == nil else { return }
            waiting = Task {
                while !Task.isCancelled {
                    if moves {
                        try? await Task.sleep(for: .seconds(max(0.016, rest.left(now: now))))
                    } else if rest.looks(now: now) {
                        looksAgain()
                    } else {
                        waiting = nil
                        rest.asked()?.set()
                        return
                    }
                }
            }
        }

        private static func looksAgain() {
            let number = NSWindow.windowNumber(at: NSEvent.mouseLocation, belowWindowWithWindowNumber: 0)
            guard let window = NSApp.window(withWindowNumber: number), let look = look(in: window, at: window.mouseLocationOutsideOfEventStream) else { return }
            NSApp.postEvent(look, atStart: false)
        }

        /// SwiftUI and AppKit find what lies under the pointer when it moves, also by nothing.
        private static func look(in window: NSWindow, at place: CGPoint) -> NSEvent? {
            NSEvent.mouseEvent(
                with: .mouseMoved, location: place, modifierFlags: NSEvent.modifierFlags, timestamp: now, windowNumber: window.windowNumber, context: nil,
                eventNumber: 0, clickCount: 0, pressure: 0)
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
