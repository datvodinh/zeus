#if os(macOS)
    import AppKit
    import QuartzCore
    import SwiftUI

    /// Trial only, never merged: what makes the scroll bar of a page show as the app opens, and who reads what is on it. Its
    /// lines in the log begin with K.
    @MainActor
    enum MacLaunch {
        private static var follows = 0
        private static var asks = 0
        private static var marks = 0

        static func watches() {
            MacTrial.warms(6000)
            if let flash = class_getInstanceMethod(NSScrollView.self, #selector(NSScrollView.flashScrollers)),
                let ours = class_getInstanceMethod(NSScrollView.self, #selector(NSScrollView.flashAndSay))
            {
                method_exchangeImplementations(flash, ours)
            }
            if without("marks"), let marks = class_getInstanceMethod(NSView.self, NSSelectorFromString("setNeedsLayout:")),
                let ours = class_getInstanceMethod(NSView.self, #selector(NSView.marksAndSays(_:)))
            {
                method_exchangeImplementations(marks, ours)
            }
            let names: [(Notification.Name, String)] = [
                (NSWindow.didBecomeKeyNotification, "key"), (NSWindow.didBecomeMainNotification, "main"),
                (NSWindow.didChangeOcclusionStateNotification, "seen or not"), (NSWindow.didResizeNotification, "resized")
            ]
            for (name, word) in names {
                NotificationCenter.default.addObserver(forName: name, object: nil, queue: nil) { _ in
                    MainActor.assumeIsolated { says("window \(word): \(windows)") }
                }
            }
        }

        /// Who reads what is on the page: another app, or AppKit in here.
        static func asked(_ what: String) {
            guard MacTrial.logs, asks < 60 else { return }
            asks += 1
            MacTrial.warms(1200)
            let names = stack(3, 40)
            let outside = names.contains { $0.contains("MIG") }
            says("\(what) was asked by \(outside ? "another app" : "this app"): " + names.prefix(outside ? 6 : 32).joined(separator: " < "))
        }

        /// Who has a view laid out while an edge moves, in 3 of 100 steps.
        fileprivate static func marked(_ view: NSView) {
            guard Edges.shared.moves, marks < 300, (40..<43).contains(Edges.shared.count % 100) else { return }
            marks += 1
            let name = String(describing: type(of: view)).prefix(60)
            MacTrial.line(
                String(format: "M %.1f ", MacTrial.now) + "\(name) \(UInt(bitPattern: ObjectIdentifier(view).hashValue) % 9973) by " + stack(3, 26).joined(separator: " < "))
        }

        static func geometry(_ word: String, _ now: FeedGeometry, holds: Bool) {
            MacTrial.line(String(format: "G %.1f ", MacTrial.now) + "\(word) \(holds ? "holds" : "free") wide \(now.wide) high \(now.high) left \(now.left)")
        }

        static func word<Page: KeptPage>(_ page: Page.Type) -> String {
            Page.covers ? "chat" : page == MacThread.self ? "thread" : "lists"
        }

        static func says(_ what: String) { MacTrial.line(String(format: "K %.1f ", MacTrial.now) + what) }

        static func stack(_ from: Int, _ most: Int) -> [String] {
            Thread.callStackSymbols.dropFirst(from).prefix(most).map { line in
                line.split(separator: " ", maxSplits: 3, omittingEmptySubsequences: true).last.map(String.init) ?? line
            }
        }

        private static var windows: String {
            NSApp.windows.map { "\(Int($0.frame.width))x\(Int($0.frame.height))\($0.isVisible ? " on" : " off")\($0.occlusionState.contains(.visible) ? " seen" : "")" }
                .joined(separator: ", ")
        }

        /// Everything that changes about the bar of the first pages, and every step of them that the app itself makes.
        static func follows(_ scroll: NSScrollView) {
            guard MacTrial.logs, follows < 8 else { return }
            follows += 1
            let me = follows
            scroll.contentView.postsBoundsChangedNotifications = true
            NotificationCenter.default.addObserver(forName: NSView.boundsDidChangeNotification, object: scroll.contentView, queue: nil) { [weak scroll] _ in
                MainActor.assumeIsolated { if let scroll { says("page \(me) stands \(place(scroll))") } }
            }
            says("page \(me) \(scroll.window == nil ? "out of the window" : "in window"), bar \(scroll.verticalScroller == nil ? "none" : "there"), \(place(scroll)), \(windows)")
            Task {
                var last = ""
                for _ in 0..<400 {
                    let now = bar(scroll)
                    if now != last { says("page \(me) bar \(now)") }
                    last = now
                    try? await Task.sleep(for: .milliseconds(8))
                }
            }
        }

        private static func place(_ scroll: NSScrollView) -> String {
            let (clip, insets) = (scroll.contentView.bounds, scroll.contentInsets)
            return String(
                format: "y %.1f of %.1f, page %.0fx%.0f, insets %.0f %.0f", clip.minY, scroll.documentView?.frame.height ?? 0, clip.width, clip.height, insets.top,
                insets.bottom)
        }

        private static func bar(_ scroll: NSScrollView) -> String {
            guard let bar = scroll.verticalScroller else { return "none" }
            let own = String(
                format: "alpha %.2f hidden %d %.0fx%.0f knob %.2f style %d ", bar.alphaValue, bar.isHidden ? 1 : 0, bar.frame.width, bar.frame.height,
                bar.knobProportion, scroll.scrollerStyle.rawValue)
            return own + (bar.layer.map { opacities($0, depth: 3) } ?? "no layer")
        }

        private static func opacities(_ layer: CALayer, depth: Int) -> String {
            let own = String(format: "%.1f", (layer.presentation() ?? layer).opacity) + (layer.isHidden ? "h" : "")
            guard depth > 0, let under = layer.sublayers, !under.isEmpty else { return own }
            return own + "(" + under.map { opacities($0, depth: depth - 1) }.joined(separator: " ") + ")"
        }
    }

    extension NSScrollView {
        /// Changes places with `flashScrollers`.
        @objc fileprivate func flashAndSay() {
            MacLaunch.says("flash by " + MacLaunch.stack(2, 26).joined(separator: " < "))
            flashAndSay()
        }
    }

    extension NSView {
        /// Changes places with `needsLayout = `.
        @objc fileprivate func marksAndSays(_ on: Bool) {
            if on { MacLaunch.marked(self) }
            marksAndSays(on)
        }
    }

    /// Trial only: the host of a page, which says how long it takes to lay itself out.
    final class PageHost<Page: KeptPage>: NSHostingView<Page> {
        private let word = MacLaunch.word(Page.self)
        private var moved = 0.0

        /// Each move of the pointer once, whoever tells it.
        override func mouseMoved(with event: NSEvent) {
            let again = event.timestamp == moved
            MacHover.says("\(word) moved\(again ? " again" : "")", event, self)
            guard !again || without("alone") else { return }
            moved = event.timestamp
            super.mouseMoved(with: event)
        }

        override func mouseEntered(with event: NSEvent) {
            MacHover.says("\(word) entered", event, self)
            super.mouseEntered(with: event)
        }

        override func mouseExited(with event: NSEvent) {
            MacHover.says("\(word) exited", event, self)
            super.mouseExited(with: event)
        }

        override func layout() {
            let began = MacTrial.now
            MacTrial.took(word) { super.layout() }
            let took = MacTrial.now - began
            if took > 0.1 { MacTrial.line(String(format: "L %.1f ", began) + word + String(format: " %.1f", took)) }
        }
    }

    /// Trial only: what a page hears of the pointer. Its lines in the log begin with H.
    @MainActor
    enum MacHover {
        private static var told: Set<String> = []

        static func says(_ what: String, _ event: NSEvent, _ view: NSView) {
            guard MacTrial.logs else { return }
            MacTrial.warms(400)
            let (at, first) = (event.locationInWindow, view.window?.firstResponder)
            let chain = (first as? NSView)?.isDescendant(of: view) == true
            line("\(what) at \(Int(at.x)) \(Int(at.y)), first is \(first.map { MacFocus.name($0) } ?? "nobody")\(chain ? " in here" : "")")
            let areas = view.trackingAreas.map { "\($0.options.rawValue) of \($0.owner.map { MacFocus.name($0) } ?? "nobody")" }.joined(separator: ", ")
            let word = "\(MacFocus.name(view)) has \(areas), the window \(view.window?.acceptsMouseMovedEvents == true ? "takes" : "does not take") moves"
            if told.insert(word).inserted { line(word) }
        }

        static func line(_ words: String) { MacTrial.line(String(format: "H %.1f ", MacTrial.now) + words) }
    }

    /// Trial only: who reads a page, and whether that is let in.
    @MainActor
    enum MacReads {
        private typealias AtPoint = @convention(c) (NSView, Selector, NSPoint) -> AnyObject?
        private typealias Under = @convention(c) (NSView, Selector) -> NSArray?

        private static var heard: Set<ObjectIdentifier> = []
        private static let read = NSHashTable<NSView>.weakObjects()

        static func listens(to host: NSView, as word: String) {
            guard MacTrial.logs || without("shuts"), let kind = object_getClass(host), heard.insert(ObjectIdentifier(kind)).inserted else { return }
            let (hit, under) = (NSSelectorFromString("accessibilityHitTest:"), NSSelectorFromString("accessibilityChildren"))
            if let own = class_getInstanceMethod(kind, hit) {
                let before = unsafeBitCast(method_getImplementation(own), to: AtPoint.self)
                let now: @convention(block) (NSView, NSPoint) -> AnyObject? = { view, point in
                    MacLaunch.asked("the \(word) at a point\(read.contains(view) ? "" : ", never read before,")")
                    return without("shuts") && !read.contains(view) ? view : before(view, hit, point)
                }
                class_replaceMethod(kind, hit, imp_implementationWithBlock(now), method_getTypeEncoding(own))
            }
            if let own = class_getInstanceMethod(kind, under) {
                let before = unsafeBitCast(method_getImplementation(own), to: Under.self)
                let now: @convention(block) (NSView) -> NSArray? = { view in
                    MacLaunch.asked("the \(word)'s children\(read.contains(view) ? "" : ", for the first time,")")
                    if without("shuts"), !read.contains(view) {
                        read.add(view)
                        var parts = 0
                        let began = MacTrial.now
                        for one in before(view, under) ?? [] { reads(one, &parts) }
                        MacLaunch.says(String(format: "read down to the words, %d parts, took %.1f ms", parts, MacTrial.now - began))
                    }
                    read.add(view)
                    return before(view, under)
                }
                class_replaceMethod(kind, under, imp_implementationWithBlock(now), method_getTypeEncoding(own))
            }
        }

        private static func reads(_ part: Any, _ parts: inout Int) {
            let asks = NSSelectorFromString("accessibilityChildren")
            parts += 1
            guard let part = part as? NSObject, part.responds(to: asks), let under = part.perform(asks)?.takeUnretainedValue() as? [Any] else { return }
            for one in under { reads(one, &parts) }
        }
    }
#endif
