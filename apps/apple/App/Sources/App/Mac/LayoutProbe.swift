#if DEBUG && os(macOS)
    import AppKit
    import ObjectiveC
    import QuartzCore

    /// Counts the window's constraint passes in one turn of the run loop and says what moved between them.
    @MainActor
    enum LayoutProbe {
        static let slides = ProcessInfo.processInfo.environment["E2E_PROBE_SLIDES"] == "1"
        private static var passes = 0
        private static var posts = 0
        private static var most = 0
        private static var lines = 0
        private static var began = 0.0
        private static var before: [String: String] = [:]
        private static var stacks: Set<String> = []

        static func start() {
            guard ProcessInfo.processInfo.environment["E2E_LAYOUT_PROBE"] == "1" else { return }
            say("starts, slides \(slides), bars \(UserDefaults.standard.string(forKey: "AppleShowScrollBars") ?? "-"), style \(NSScroller.preferredScrollerStyle.rawValue)")
            hook("updateConstraintsIfNeeded") { pass($0) }
            hook("_postWindowNeedsUpdateConstraints") { _ in post() }
            let watch = CFRunLoopActivity.beforeWaiting.rawValue | CFRunLoopActivity.afterWaiting.rawValue
            let observer = CFRunLoopObserverCreateWithHandler(nil, watch, true, CFIndex.max) { _, _ in MainActor.assumeIsolated { turn() } }
            CFRunLoopAddObserver(CFRunLoopGetMain(), observer, .commonModes)
        }

        private static func hook(_ name: String, _ first: @escaping @MainActor (NSWindow) -> Void) {
            typealias Plain = @convention(c) (AnyObject, Selector) -> Int
            let selector = NSSelectorFromString(name)
            guard let method = class_getInstanceMethod(NSWindow.self, selector) else {
                say("no \(name)")
                return
            }
            let original = unsafeBitCast(method_getImplementation(method), to: Plain.self)
            let block: @convention(block) (NSWindow) -> Int = { window in
                MainActor.assumeIsolated { first(window) }
                return original(window, selector)
            }
            method_setImplementation(method, imp_implementationWithBlock(block))
        }

        private static func pass(_ window: NSWindow) {
            guard window.styleMask.contains(.titled) else { return }
            if passes == 0 { began = CACurrentMediaTime() }
            passes += 1
            guard passes > 5, lines < 6000 else { return }
            let now = frames(window)
            if passes > 6, passes < 19 || passes % 16 == 0 {
                let moved = now.filter { before[$0.key] != $0.value }.sorted { $0.key < $1.key }
                say("pass \(passes) at \(ms()) ms, posts \(posts), views \(now.count), moved \(moved.count)")
                for (key, value) in moved.prefix(8) { say("    \(key): \(before[key] ?? "new") -> \(value)") }
            }
            before = now
        }

        private static func post() {
            posts += 1
            guard passes > 6, passes < 12, stacks.count < 14 else { return }
            let symbols = Thread.callStackSymbols.dropFirst(5).prefix(60).map { line in
                line.split(separator: " ", omittingEmptySubsequences: true).dropFirst(3).first.map(String.init) ?? line
            }
            if stacks.insert(symbols.joined()).inserted { say("stack \(stacks.count) at pass \(passes)\n      " + symbols.joined(separator: "\n      ")) }
        }

        private static func turn() {
            if passes > most {
                most = passes
                say("most \(most)")
            }
            if passes > 6 { say("turn of \(passes) passes, \(posts) posts, \(ms()) ms") }
            passes = 0
            posts = 0
            before = [:]
        }

        private static func ms() -> Int { Int((CACurrentMediaTime() - began) * 1000) }

        private static func frames(_ window: NSWindow) -> [String: String] {
            var found: [String: String] = [:]
            func walk(_ view: NSView, _ path: String) {
                let kind = String(String(describing: type(of: view)).prefix(40))
                let at = view.convert(view.bounds, to: nil)
                var words = "\(at.minX.rounded(.toNearestOrEven)),\(at.minY.rounded(.toNearestOrEven)) \(at.width)x\(at.height)"
                if view.isHidden { words += " hidden" }
                if let clip = view as? NSClipView { words += " scrolled \(clip.bounds.origin.y)" }
                if let scroll = view as? NSScrollView {
                    let edges = scroll.contentInsets
                    words += " insets \(edges.top),\(edges.bottom) style \(scroll.scrollerStyle.rawValue) bar \(scroll.hasVerticalScroller)"
                }
                found["\(path) \(kind)"] = words
                for (i, inner) in view.subviews.enumerated() { walk(inner, "\(path).\(i)") }
            }
            if let root = window.contentView?.superview ?? window.contentView { walk(root, "0") }
            return found
        }

        private static func say(_ words: String) {
            lines += 1
            FileHandle.standardError.write(Data("PROBE \(words)\n".utf8))
        }
    }
#endif
