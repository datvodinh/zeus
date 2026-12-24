#if os(macOS)
    import AppKit
    import AppRules
    import SwiftUI

    struct MouseHand: NSViewRepresentable {
        let size: CGSize
        let send: (ScreenInputEvent) -> Void

        func makeNSView(context: Context) -> MouseView { MouseView(self) }

        func updateNSView(_ view: MouseView, context: Context) { view.hand = self }
    }

    final class MouseView: NSView {
        private static let names: [NSEvent.SpecialKey: String] = [
            .leftArrow: "left", .rightArrow: "right", .upArrow: "up", .downArrow: "down", .delete: "backspace", .deleteForward: "delete",
            .carriageReturn: "enter", .enter: "enter", .tab: "tab", .backTab: "tab", .home: "home", .end: "end", .pageUp: "pageup",
            .pageDown: "pagedown"
        ]
        private static let ours: Set<String> = ["w", "q", "h", "m", ",", "`"]
        private static let notch = 14.0

        var hand: MouseHand
        private var start = CGPoint.zero
        private var left = 0.0

        init(_ hand: MouseHand) {
            self.hand = hand
            super.init(frame: .zero)
        }

        @available(*, unavailable)
        required init?(coder: NSCoder) { nil }

        override var acceptsFirstResponder: Bool { true }
        override var isFlipped: Bool { true }

        override func viewDidMoveToWindow() {
            super.viewDidMoveToWindow()
            window?.makeFirstResponder(self)
        }

        override func mouseDown(with event: NSEvent) {
            window?.makeFirstResponder(self)
            start = place(event)
        }

        override func mouseUp(with event: NSEvent) {
            let end = place(event)
            if hypot(end.x - start.x, end.y - start.y) < 4 {
                click(end)
                return
            }
            let (a, b) = (pixel(start), pixel(end))
            hand.send(ScreenInputEvent(action: "drag", x: Int(a.x), y: Int(a.y), toX: Int(b.x), toY: Int(b.y)))
        }

        override func rightMouseDown(with event: NSEvent) { click(place(event), button: "right") }

        override func scrollWheel(with event: NSEvent) {
            let by = -event.scrollingDeltaY
            left += event.hasPreciseScrollingDeltas ? by / Self.notch : by < 0 ? -3 : by > 0 ? 3 : 0
            let turns = left.rounded(.towardZero)
            guard turns != 0 else { return }
            left -= turns
            let p = pixel(place(event))
            hand.send(ScreenInputEvent(action: "scroll", x: Int(p.x), y: Int(p.y), dy: Int(turns)))
        }

        override func keyDown(with event: NSEvent) { press(event) }

        override func performKeyEquivalent(with event: NSEvent) -> Bool {
            guard window?.firstResponder === self, event.modifierFlags.contains(.command) else { return super.performKeyEquivalent(with: event) }
            let key = event.charactersIgnoringModifiers?.lowercased() ?? ""
            if Self.ours.contains(key) || (key == "f" && event.modifierFlags.contains(.control)) { return super.performKeyEquivalent(with: event) }
            press(event)
            return true
        }

        private func press(_ event: NSEvent) {
            let flags = event.modifierFlags
            let mods = [(NSEvent.ModifierFlags.control, "ctrl"), (.option, "option"), (.command, "cmd"), (.shift, "shift")]
                .filter { flags.contains($0.0) }
                .map(\.1)
            let named = event.keyCode == 53 ? "esc" : event.specialKey.flatMap { Self.names[$0] }
            if let named {
                hand.send(ScreenInputEvent(action: "key", text: named, mods: mods))
                return
            }
            if !flags.contains(.control), !flags.contains(.command) {
                if let text = event.characters, !text.isEmpty { hand.send(ScreenInputEvent(action: "type", text: text)) }
            } else if let key = event.charactersIgnoringModifiers, !key.isEmpty {
                hand.send(ScreenInputEvent(action: "key", text: key.lowercased(), mods: mods))
            }
        }

        private func click(_ p: CGPoint, button: String = "") {
            let p = pixel(p)
            hand.send(ScreenInputEvent(action: "click", x: Int(p.x), y: Int(p.y), button: button))
        }

        private func place(_ event: NSEvent) -> CGPoint { convert(event.locationInWindow, from: nil) }

        private func pixel(_ p: CGPoint) -> CGPoint { hand.size.pixel(at: p, in: bounds.size) }
    }
#endif
