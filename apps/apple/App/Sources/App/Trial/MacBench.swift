#if os(macOS)
    import AppKit
    import QuartzCore

    /// Trial only. Scrolls the open chat up and down by itself, once for every way to build it, and writes for each how
    /// long the main thread was busy. The numbers of two ways tell what the part costs that one of them leaves out.
    @MainActor
    final class MacBench: NSObject {
        static let shared = MacBench()
        private static let ways: [(name: String, off: Set<String>)] = [
            ("full", []),
            ("loud", ["quiet"]),
            ("still-window", ["movable"]),
            ("no-status-item", ["menubar"]),
            ("no-edge-shade", ["shade"]),
            ("no-scroll-watch", ["watch"]),
            ("no-menu", ["menu"]),
            ("no-tools", ["tools"]),
            ("no-hangs", ["hangs"]),
            ("no-sided", ["sided"]),
            ("no-acts", ["acts"]),
            ("no-rides", ["rides"]),
            ("no-found", ["found"]),
            ("no-swap", ["swap"]),
            ("no-cards", ["cards"]),
            ("content", ["acts", "rides", "found", "swap"]),
            ("content-still", ["acts", "rides", "found", "swap", "movable", "menubar"]),
            ("text", ["blocks"]),
            ("text-bare", ["blocks", "acts", "rides", "found", "swap", "cards"]),
            ("whole", ["lazy"]),
            ("whole-content", ["lazy", "acts", "rides", "found", "swap"]),
            ("hosts", ["one-tree"]),
            ("hosts-still", ["one-tree", "movable", "menubar"])
        ]
        private static let pace: CGFloat = 20
        private static let count = 360

        private weak var page: NSScrollView?
        private var link: CADisplayLink?
        private var way: CGFloat = 0
        private var left = 0
        private var ticks: [Double] = []
        private var ended: CheckedContinuation<Void, Never>?
        private var lines: [String] = []

        func starts() {
            Task {
                try? await Task.sleep(for: .seconds(12))
                let only = ProcessInfo.processInfo.environment["ZEUS_BENCH"].map { Set($0.split(separator: ",").map(String.init)) }
                let ways = Self.ways.filter { only?.contains($0.name) ?? true }
                try? "".write(to: MacTrial.file("zeus-bench.txt"), atomically: true, encoding: .utf8)
                print("ZEUS_TRIAL bench: \(MacTrial.file("zeus-bench.txt").path)")
                says("way pass direction points ticks frames/s late% | turns mean median p90 p95 p99 max busy/step | rows")
                guard let first = ways.first else { return }
                await runs(first, pass: 0)
                for pass in 1...2 { for way in pass == 1 ? ways : ways.reversed() { await runs(way, pass: pass) } }
                says("done")
            }
        }

        private func says(_ line: String) { MacTrial.writes([line], to: "zeus-bench.txt") }

        private func runs(_ one: (name: String, off: Set<String>), pass: Int) async {
            MacTrial.shared.leaves(out: one.off.union(MacTrial.words))
            try? await Task.sleep(for: .seconds(one.off.isDisjoint(with: ["lazy", "one-tree"]) ? 2.5 : 5))
            guard let page = finds() else {
                says("\(one.name) \(pass) no long chat is open")
                return
            }
            self.page = page
            for up in [true, false] {
                MacTrial.forgets()
                let from = page.contentView.bounds.minY
                post(NSScrollView.willStartLiveScrollNotification)
                if one.off.contains("movable") { page.window?.isMovable = false }
                await goes(up: up)
                if one.off.contains("movable") { page.window?.isMovable = true }
                let turns = MacTrial.turns
                MacTrial.keeps = false
                post(NSScrollView.didEndLiveScrollNotification)
                writes(one.name, pass, up, abs(page.contentView.bounds.minY - from), turns)
                try? await Task.sleep(for: .milliseconds(500))
            }
        }

        private func finds() -> NSScrollView? {
            var found: NSScrollView?
            func looks(_ view: NSView) {
                if let page = view as? NSScrollView, let document = page.documentView, document.frame.height > page.frame.height * 2,
                    page.frame.width > (found?.frame.width ?? 300), document.frame.width < page.frame.width + 2
                {
                    found = page
                }
                for inner in view.subviews { looks(inner) }
            }
            for window in NSApp.windows where window.isVisible && window.canBecomeMain { if let root = window.contentView { looks(root) } }
            return found
        }

        private func post(_ name: Notification.Name) { if let page { NotificationCenter.default.post(name: name, object: page) } }

        private func goes(up: Bool) async {
            guard let page else { return }
            way = up ? -Self.pace : Self.pace
            left = Self.count
            ticks = []
            await withCheckedContinuation { done in
                ended = done
                MacTrial.keeps = true
                let link = page.displayLink(target: self, selector: #selector(steps))
                link.preferredFrameRateRange = CAFrameRateRange(minimum: 80, maximum: 120, preferred: 120)
                link.add(to: .main, forMode: .common)
                self.link = link
            }
        }

        @objc private func steps(_ link: CADisplayLink) {
            guard let page else { return }
            let clip = page.contentView
            let wished = clip.bounds.offsetBy(dx: 0, dy: way)
            guard left > 0, abs(clip.constrainBoundsRect(wished).minY - wished.minY) < 1 else {
                link.invalidate()
                self.link = nil
                ended?.resume()
                ended = nil
                return
            }
            left -= 1
            ticks.append(MacTrial.now)
            MacTrial.note("step")
            clip.scroll(to: wished.origin)
            page.reflectScrolledClipView(clip)
            post(NSScrollView.didLiveScrollNotification)
        }

        private func writes(_ name: String, _ pass: Int, _ up: Bool, _ points: CGFloat, _ turns: [MacTrial.Turn]) {
            let gaps = zip(ticks.dropFirst(), ticks).map { $0 - $1 }
            let took = turns.filter { $0.notes["step"] != nil }.map(\.took).sorted()
            guard gaps.count > 10, !took.isEmpty else {
                says("\(name) \(pass) too short")
                return
            }
            let at: (Double) -> Double = { took[min(took.count - 1, Int(Double(took.count) * $0))] }
            let busy = turns.reduce(0) { $0 + $1.took }
            let rows = turns.reduce(0) { $0 + ($1.notes["row"] ?? 0) }
            let icons = turns.reduce(0) { $0 + ($1.notes["status-item"] ?? 0) }
            let rate = Double(gaps.count) * 1000 / gaps.reduce(0, +)
            let late = Double(gaps.count { $0 > 12.5 }) * 100 / Double(gaps.count)
            let mean = took.reduce(0, +) / Double(took.count)
            says(
                "\(name) \(pass) \(up ? "up" : "down") \(Int(points)) \(ticks.count) "
                    + String(format: "%.1f %.1f | ", rate, late)
                    + String(format: "%d %.2f %.2f %.2f %.2f %.2f %.1f %.2f", took.count, mean, at(0.5), at(0.9), at(0.95), at(0.99), took.last ?? 0, busy / Double(ticks.count))
                    + " | \(rows) \(icons)")
        }
    }
#endif
