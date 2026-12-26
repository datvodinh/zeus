#if os(macOS)
    import AppKit
    import AppRules

    /// Stands between the app and `NSCursor.set`. AppKit and SwiftUI set the pointer for every step of a page under it, and
    /// with pointer colors of your own macOS 27 draws its picture anew each time, which takes more than half a frame.
    @MainActor
    enum MacPointer {
        private static var rest = PointerRest<NSCursor>()
        private static var waits: Task<Void, Never>?
        private static var now: Double { ProcessInfo.processInfo.systemUptime }

        static func rests() {
            guard let set = class_getInstanceMethod(NSCursor.self, #selector(NSCursor.set)),
                let ours = class_getInstanceMethod(NSCursor.self, #selector(NSCursor.setIfNew))
            else { return }
            if !MacTrial.words.contains("pointer-rects") { method_exchangeImplementations(set, ours) }
            let center = NotificationCenter.default
            center.addObserver(forName: NSScrollView.didLiveScrollNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated { moved() }
            }
            center.addObserver(forName: NSApplication.didBecomeActiveNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated { rest.forgets() }
            }
        }

        fileprivate static func draws(_ pointer: NSCursor) -> Bool { rest.draws(pointer, at: NSEvent.mouseLocation, now: now) }

        private static func moved() {
            rest.moved(now: now)
            guard waits == nil else { return }
            let rects = MacTrial.words.contains("pointer-rects") || MacTrial.words.contains("pointer-both") ? NSApp.keyWindow : nil
            rects?.disableCursorRects()
            waits = Task {
                while rest.left(now: now) > 0 { try? await Task.sleep(for: .seconds(rest.left(now: now))) }
                waits = nil
                rects?.enableCursorRects()
                rest.rested()?.set()
            }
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
