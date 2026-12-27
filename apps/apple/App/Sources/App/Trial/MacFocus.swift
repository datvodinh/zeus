#if os(macOS)
    import AppKit
    import SwiftUI

    /// Trial only, never merged: who has the keys after each click and each key. Its lines in the log begin with F.
    @MainActor
    enum MacFocus {
        static func starts() {
            NSEvent.addLocalMonitorForEvents(matching: [.leftMouseDown, .leftMouseUp, .keyDown]) { event in
                MainActor.assumeIsolated {
                    MacTrial.warms(1500)
                    says("\(what(event)), first is \(who(event.window))")
                    if event.type == .leftMouseDown, without("clean") { clears(for: event) }
                    looks(event)
                }
                return event
            }
            guard MacTrial.logs, let makes = class_getInstanceMethod(NSWindow.self, #selector(NSWindow.makeFirstResponder(_:))),
                let ours = class_getInstanceMethod(NSWindow.self, #selector(NSWindow.makesAndSays(_:)))
            else { return }
            method_exchangeImplementations(makes, ours)
        }

        /// Word `clean`: words that are selected are let go of before a click elsewhere arrives there.
        private static func clears(for event: NSEvent) {
            guard let window = event.window, let first = window.firstResponder as? NSView, name(first).contains("TextInteraction") else { return }
            guard let hit = hit(event), hit !== first, !hit.isDescendant(of: first) else { return }
            says("clean: \(name(first)) lets go for \(name(hit)), \(window.makeFirstResponder(nil))")
        }

        private static func looks(_ event: NSEvent) {
            guard MacTrial.logs, let window = event.window else { return }
            let (kind, copies) = (short(event), event.type == .keyDown && event.modifierFlags.contains(.command))
            Task {
                for ms in [30, 120, 500] {
                    try? await Task.sleep(for: .milliseconds(ms))
                    says("\(ms) ms on after \(kind), first is \(who(window))" + (copies ? ", \(copied)" : ""))
                }
            }
        }

        private static func hit(_ event: NSEvent) -> NSView? {
            guard let page = event.window?.contentView else { return nil }
            return page.hitTest(page.superview?.convert(event.locationInWindow, from: nil) ?? event.locationInWindow)
        }

        private static func short(_ event: NSEvent) -> String {
            switch event.type {
            case .leftMouseDown: "down"
            case .leftMouseUp: "up"
            default: event.modifierFlags.contains(.command) ? "command \(event.charactersIgnoringModifiers ?? "")" : "a key"
            }
        }

        private static func what(_ event: NSEvent) -> String {
            guard MacTrial.logs else { return "" }
            switch event.type {
            case .leftMouseDown:
                let (at, on) = (event.locationInWindow, hit(event).map { "\(name($0)) in \(place($0))" } ?? "nothing")
                return "down at \(Int(at.x)) \(Int(at.y)) on \(on)"
            case .keyDown where event.modifierFlags.contains(.command): return "\(short(event)), \(copying)"
            default: return short(event)
            }
        }

        /// Where the words of Copy in the menu would come from.
        private static var copying: String {
            let copy = #selector(NSText.copy(_:))
            let menu = NSApp.mainMenu?.items.compactMap(\.submenu).first { $0.items.contains { $0.action == copy } }
            menu?.update()
            let on = menu?.items.first { $0.action == copy }.map { $0.isEnabled ? "on" : "off" } ?? "missing"
            return "copy goes to \(NSApp.target(forAction: copy).map { name($0) } ?? "nobody"), the menu's is \(on)"
        }

        private static var copied: String { "copies so far \(NSPasteboard.general.changeCount), letters \(NSPasteboard.general.string(forType: .string)?.count ?? 0)" }

        private static func who(_ window: NSWindow?) -> String {
            guard MacTrial.logs, let first = window?.firstResponder else { return "nobody" }
            var words = name(first)
            if let text = first as? NSTextView {
                words += " (\(text.isFieldEditor ? "editor" : "own") for \(text.delegate.map { name($0) } ?? "nobody"), "
                words += "\(text.string.count) letters, \(text.selectedRange().length) selected)"
            }
            if let view = first as? NSView { words += " in \(place(view))" }
            return words + ", keys go to \(NSTextInputContext.current.map { name($0.client) } ?? "none")"
        }

        private static func place(_ view: NSView) -> String {
            guard view.window != nil else { return "no window" }
            var at: NSView? = view
            while let now = at {
                if name(now).hasPrefix("PageHost") { return name(now) }
                at = now.superview
            }
            return "the window"
        }

        static func name(_ one: Any) -> String { String(String(describing: type(of: one)).prefix(70)) }

        static func says(_ what: String) { MacTrial.line(String(format: "F %.1f ", MacTrial.now) + what) }
    }

    extension NSWindow {
        /// Changes places with `makeFirstResponder`.
        @objc fileprivate func makesAndSays(_ next: NSResponder?) -> Bool {
            let was = firstResponder.map { MacFocus.name($0) } ?? "nobody"
            let took = makesAndSays(next)
            let way = MacLaunch.stack(2, 14).joined(separator: " < ")
            MacFocus.says("\(next.map { MacFocus.name($0) } ?? "nobody") made first after \(was): \(took), by \(way)")
            return took
        }
    }
#endif
