#if DEBUG && os(macOS)
    import AppKit
    import AppRules
    import SwiftUI

    struct Drive: View {
        @Environment(Nav.self) private var nav
        private static let on = ProcessInfo.processInfo.environment["E2E_DRIVE"] == "1"
        private static let asks = ["w800", "w900", "w1000", "w1100", "w1280", "w1500", "sweep", "tall", "divider", "pane", "side", "both", "once"]
        private static let places: [String: Route] = ["inbox": .inbox, "agenda": .agenda, "machines": .machines]
        private static let more = ["inbox", "agenda", "machines", "chat", "hide", "show", "open", "close"]
        private static let hits = ["thread-card", "file-row", "pane-back", "new-thread", "overview-files", "overview-threads", "overview-schedules", "open-threads", "add-file"]

        var body: some View {
            if Self.on {
                HStack(spacing: 0) {
                    ForEach(Self.asks + Self.more + Self.hits.map { "hit-\($0)" }, id: \.self) { ask in
                        Button {
                            Task { await run(ask) }
                        } label: {
                            Color.white.opacity(0.01).frame(width: 2, height: 2)
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel(ask)
                        .accessibilityIdentifier("drive-\(ask)")
                    }
                }
            }
        }

        private func run(_ ask: String) async {
            let set = NSWorkspace.shared
            say("reduce motion \(set.accessibilityDisplayShouldReduceMotion), transparency \(set.accessibilityDisplayShouldReduceTransparency)")
            let shown = NSApp.windows.filter { $0.isVisible && $0.styleMask.contains(.titled) }
            guard let window = shown.max(by: { $0.frame.width * $0.frame.height < $1.frame.width * $1.frame.height }) else {
                say("no window for \(ask)")
                return
            }
            if ask.hasPrefix("hit-") {
                await hit(String(ask.dropFirst(4)), in: window)
            } else if let place = Self.places[ask] {
                nav.open(place)
            } else if let wide = Double(ask.dropFirst()), ask.hasPrefix("w") {
                size(window, wide, 800)
            } else {
                switch ask {
                case "sweep":
                    live(window, true)
                    for (a, b, by) in [(1280.0, 800.0, 10.0), (800, 1480, 10), (1480, 800, 3), (800, 1280, 3)] { await slide(window, a, b, by, left: false) }
                    for (a, b, by) in [(1280.0, 800.0, 10.0), (800, 1280, 10)] { await slide(window, a, b, by, left: true) }
                    live(window, false)
                case "tall":
                    live(window, true)
                    for high in Array(stride(from: 800.0, to: 520, by: -7)) + Array(stride(from: 520.0, to: 900, by: 7)) + [800] {
                        size(window, window.frame.width, high)
                        await rest(8)
                    }
                    live(window, false)
                case "divider": await divide(window)
                case "pane": for _ in 0..<8 { nav.togglePane(); await rest(130) }
                case "side": for _ in 0..<8 { withAnimation(.travel) { nav.showSide(!nav.sideShown) }; await rest(130) }
                case "both":
                    live(window, true)
                    for i in 0..<120 {
                        if i % 20 == 0 { nav.togglePane() }
                        if i % 30 == 10 { withAnimation(.travel) { nav.showSide(!nav.sideShown) } }
                        size(window, 1280 - abs(Double(i % 60) - 30) * 14, 800)
                        await rest(8)
                    }
                    size(window, 1280, 800)
                    live(window, false)
                case "chat": if let p = nav.lastProject { nav.open(.chat(p)) }
                case "hide": nav.showSide(false)
                case "show": nav.showSide(true)
                case "open": if !nav.paneShown { nav.togglePane() }
                case "close": if nav.paneShown { nav.togglePane() }
                default: nav.togglePane()
                }
            }
            await rest(600)
            say("did \(ask), \(Int(window.frame.width))x\(Int(window.frame.height)), side \(nav.sideShown), pane \(nav.paneShown)")
        }

        private func hit(_ id: String, in window: NSWindow) async {
            guard let root = window.contentView?.superview, let frame = Self.find(id, in: root, 0) else {
                say("hit \(id): not there")
                return
            }
            let at = window.convertPoint(fromScreen: NSPoint(x: frame.midX, y: frame.midY))
            let under = root.hitTest(root.superview?.convert(at, from: nil) ?? at)
            let before = "\(nav.current) \(nav.overviewTab) \(nav.paneShown)"
            for kind in [NSEvent.EventType.leftMouseDown, .leftMouseUp] {
                let event = NSEvent.mouseEvent(
                    with: kind, location: at, modifierFlags: [], timestamp: ProcessInfo.processInfo.systemUptime, windowNumber: window.windowNumber,
                    context: nil, eventNumber: 0, clickCount: 1, pressure: kind == .leftMouseDown ? 1 : 0)
                if let event { NSApp.postEvent(event, atStart: false) }
                await rest(60)
            }
            await rest(1200)
            let after = "\(nav.current) \(nav.overviewTab) \(nav.paneShown)"
            say("hit \(id) at \(Int(at.x)),\(Int(at.y)) on \(under.map { String(describing: type(of: $0)) } ?? "nothing"): \(before == after ? "NOTHING" : "WORKS") \(after)")
        }

        private static func find(_ id: String, in root: Any, _ deep: Int) -> NSRect? {
            guard deep < 80, let element = root as? any NSAccessibilityProtocol else { return nil }
            if element.accessibilityIdentifier() == id { return element.accessibilityFrame() }
            for child in element.accessibilityChildren() ?? [] { if let frame = find(id, in: child, deep + 1) { return frame } }
            return nil
        }

        private func slide(_ window: NSWindow, _ from: Double, _ to: Double, _ by: Double, left: Bool) async {
            let right = window.frame.maxX
            for wide in stride(from: from, through: to, by: to < from ? -by : by) {
                size(window, wide, window.frame.height)
                if left { window.setFrameOrigin(NSPoint(x: right - wide, y: window.frame.minY)) }
                await rest(8)
            }
        }

        private func divide(_ window: NSWindow) async {
            guard let root = window.contentView?.superview ?? window.contentView, let split = Self.split(root) else {
                say("no split view")
                return
            }
            for x in Array(stride(from: 240.0, to: 190, by: -3)) + Array(stride(from: 190.0, to: 330, by: 3)) + [240] {
                split.setPosition(x, ofDividerAt: 0)
                await rest(8)
            }
        }

        private static func split(_ view: NSView) -> NSSplitView? {
            if let split = view as? NSSplitView, split.isVertical, split.arrangedSubviews.count > 1 { return split }
            for inner in view.subviews { if let split = split(inner) { return split } }
            return nil
        }

        private func size(_ window: NSWindow, _ wide: Double, _ high: Double) {
            let at = window.frame
            window.setFrame(NSRect(x: at.minX, y: at.maxY - high, width: wide, height: high), display: true)
        }

        private func live(_ window: NSWindow, _ on: Bool) {
            let name = NSSelectorFromString(on ? "_startLiveResize" : "_endLiveResize")
            if window.responds(to: name) { _ = window.perform(name) } else { say("no \(NSStringFromSelector(name))") }
        }

        private func rest(_ ms: Int) async { try? await Task.sleep(for: .milliseconds(ms)) }

        private func say(_ words: String) { FileHandle.standardError.write(Data("DRIVE \(words)\n".utf8)) }
    }
#endif
