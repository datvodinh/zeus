import Foundation

/// Only on the branch try/layout-loop: `ZEUS_TRY` switches parts off, to find what lays out without end.
enum Try {
    nonisolated static let words = Set((ProcessInfo.processInfo.environment["ZEUS_TRY"] ?? "").split(separator: ",").map(String.init))

    nonisolated static func off(_ word: String) -> Bool { words.contains(word) }

    nonisolated static func says(_ line: String) { NSLog("ZEUSTRY %@", line) }
}

#if os(macOS)
    import AppKit
    import ObjectiveC

    /// Counts how often a view asks for constraints or a layout in one turn, and names the one that never stops.
    extension Try {
        @MainActor private static var counts: [String: Int] = [:]
        @MainActor private static var clears = false

        @MainActor
        static func watches() {
            swaps(#selector(setter: NSView.needsUpdateConstraints), #selector(NSView.tryConstraints(_:)))
            swaps(#selector(setter: NSView.needsLayout), #selector(NSView.tryLayout(_:)))
            says("watches, off: \(words.sorted())")
        }

        @MainActor
        private static func swaps(_ own: Selector, _ other: Selector) {
            guard let a = class_getInstanceMethod(NSView.self, own), let b = class_getInstanceMethod(NSView.self, other) else {
                says("cannot watch \(own)")
                return
            }
            method_exchangeImplementations(a, b)
        }

        @MainActor
        fileprivate static func asks(_ view: NSView, _ what: String) {
            if !clears {
                clears = true
                DispatchQueue.main.async {
                    counts = [:]
                    clears = false
                }
            }
            let key = "\(what) \(ObjectIdentifier(view))"
            let count = counts[key, default: 0] + 1
            counts[key] = count
            guard count == 40 || count == 41 else { return }
            var chain: [String] = []
            var at: NSView? = view
            while let one = at, chain.count < 14 {
                chain.append(NSStringFromClass(type(of: one)))
                at = one.superview
            }
            says(
                "LOOP \(what) \(count) times, window \(view.window?.windowNumber ?? 0), frame \(view.frame), holds \(view.subviews.map { "\(NSStringFromClass(type(of: $0))) \($0.frame)" })"
            )
            for (depth, name) in chain.enumerated() { says("LOOP in \(depth) \(name)") }
            for line in Thread.callStackSymbols.prefix(24) { says("LOOP by \(line)") }
        }
    }

    extension NSView {
        @objc fileprivate func tryConstraints(_ on: Bool) {
            if on { Try.asks(self, "constraints") }
            tryConstraints(on)
        }

        @objc fileprivate func tryLayout(_ on: Bool) {
            if on { Try.asks(self, "layout") }
            tryLayout(on)
        }
    }
#endif
