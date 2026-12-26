#if os(macOS)
    import AppKit
    import QuartzCore

    /// Trial only, never merged: what makes the scroll bar of a page show as the app opens. Its lines in the log begin with K.
    @MainActor
    enum MacLaunch {
        private static var follows = 0

        static func watches() {
            guard MacTrial.words.contains("log") else { return }
            MacTrial.warms(6000)
            if let flash = class_getInstanceMethod(NSScrollView.self, #selector(NSScrollView.flashScrollers)),
                let ours = class_getInstanceMethod(NSScrollView.self, #selector(NSScrollView.flashAndSay))
            {
                method_exchangeImplementations(flash, ours)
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
            guard MacTrial.words.contains("log") else { return }
            MacTrial.warms(1200)
            let names = Thread.callStackSymbols.dropFirst(2).prefix(40).map { line in
                line.split(separator: " ", maxSplits: 3, omittingEmptySubsequences: true).last.map(String.init) ?? line
            }
            let outside = names.contains { $0.contains("MIG") }
            says("\(what) was asked by \(outside ? "another app" : "this app"): " + names.prefix(outside ? 3 : 30).joined(separator: " < "))
        }

        static func says(_ what: String) { MacTrial.line(String(format: "K %.1f ", MacTrial.now) + what) }

        private static var windows: String {
            NSApp.windows.map { "\(Int($0.frame.width))x\(Int($0.frame.height))\($0.isVisible ? " on" : " off")\($0.occlusionState.contains(.visible) ? " seen" : "")" }
                .joined(separator: ", ")
        }

        /// Everything that changes about the bar of the first pages, and every step of them that the app itself makes.
        static func follows(_ scroll: NSScrollView) {
            guard MacTrial.words.contains("log"), follows < 8 else { return }
            follows += 1
            let me = follows
            scroll.contentView.postsBoundsChangedNotifications = true
            NotificationCenter.default.addObserver(forName: NSView.boundsDidChangeNotification, object: scroll.contentView, queue: nil) { [weak scroll] _ in
                MainActor.assumeIsolated { if let scroll { says("page \(me) stands \(place(scroll))") } }
            }
            says("page \(me) \(scroll.window == nil ? "out of the window" : "in window"), \(place(scroll)), \(windows)")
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
            let who = Thread.callStackSymbols.dropFirst(2).prefix(26).map { line in
                line.split(separator: " ", maxSplits: 3, omittingEmptySubsequences: true).last.map(String.init) ?? line
            }
            MacLaunch.says("flash by " + who.joined(separator: " < "))
            flashAndSay()
        }
    }
#endif
