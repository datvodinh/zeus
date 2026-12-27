#if os(macOS)
    import AppKit
    import SwiftUI

    /// Trial only, never merged. ZEUS_TRIAL is a list of words with commas. `log` writes what the main thread did, and for how long.
    @MainActor
    enum MacTrial {
        nonisolated static let words = Set((ProcessInfo.processInfo.environment["ZEUS_TRIAL"] ?? "").split(separator: ",").map(String.init))

        private static var began = 0.0
        private static var notes: [String: Int] = [:]
        private static var times: [String: Double] = [:]
        private static var lines: [String] = []
        private static var hot = 0.0

        static var logs: Bool { words.contains("log") }
        static var now: Double { ProcessInfo.processInfo.systemUptime * 1000 }

        static func starts() {
            guard logs else { return }
            print("ZEUS_TRIAL log: \(file("zeus-trial.log").path)")
            try? "".write(to: file("zeus-trial.log"), atomically: true, encoding: .utf8)
            TrialEars.shared.listens()
            let after = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.afterWaiting.rawValue, true, -2_000_001) { _, _ in
                MainActor.assumeIsolated { (began, notes, times) = (now, [:], [:]) }
            }
            let before = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.beforeWaiting.rawValue, true, .max) { _, _ in
                MainActor.assumeIsolated { ends() }
            }
            for one in [after, before] { CFRunLoopAddObserver(CFRunLoopGetMain(), one, .commonModes) }
        }

        /// The log goes on for so long after the last thing that happened to a page.
        static func warms(_ ms: Double) { hot = max(hot, now + ms) }

        static func line(_ words: String) { if logs, now < hot { lines.append(words) } }

        static func note(_ what: String) { if logs { notes[what, default: 0] += 1 } }

        /// How long one kind of work took in this turn of the main thread.
        static func took<T>(_ what: String, _ work: () -> T) -> T {
            guard logs else { return work() }
            let start = now
            defer {
                notes[what, default: 0] += 1
                times[what, default: 0] += now - start
            }
            return work()
        }

        private static func ends() {
            if now < hot {
                let built = notes.sorted { $0.key < $1.key }.map { one in
                    "\(one.key)x\(one.value)" + (times[one.key].map { String(format: "=%.1f", $0) } ?? "")
                }
                lines.append(String(format: "T %.1f %.1f ", began, now - began) + built.joined(separator: " "))
            } else if !lines.isEmpty {
                writes(lines)
                lines = []
            }
        }

        private static func file(_ name: String) -> URL { FileManager.default.temporaryDirectory.appending(path: name) }

        private static func writes(_ lines: [String]) {
            guard let to = try? FileHandle(forWritingTo: file("zeus-trial.log")) else { return }
            _ = try? to.seekToEnd()
            try? to.write(contentsOf: Data((lines.joined(separator: "\n") + "\n").utf8))
            try? to.close()
        }
    }

    /// Writes every wheel event, every step of a page, every click and every step of a drag into the log.
    @MainActor
    private final class TrialEars: NSObject {
        static let shared = TrialEars()

        func listens() {
            NotificationCenter.default.addObserver(self, selector: #selector(steps), name: NSScrollView.didLiveScrollNotification, object: nil)
            NSEvent.addLocalMonitorForEvents(matching: [.scrollWheel, .leftMouseDown, .leftMouseUp, .leftMouseDragged]) { event in
                MainActor.assumeIsolated { Self.shared.hears(event) }
                return event
            }
        }

        @objc private func steps(_ note: Notification) {
            MacTrial.warms(1200)
            MacTrial.note("step")
            guard let page = note.object as? NSScrollView else { return }
            MacTrial.line(String(format: "S %.1f %.2f", MacTrial.now, page.contentView.bounds.minY))
        }

        private func hears(_ event: NSEvent) {
            MacTrial.warms(1200)
            let (at, sent) = (MacTrial.now, event.timestamp * 1000)
            switch event.type {
            case .scrollWheel:
                let (phase, glide) = (Int(event.phase.rawValue), Int(event.momentumPhase.rawValue))
                MacTrial.line(String(format: "E %.1f %.2f %d %d %.1f", at, event.scrollingDeltaY, phase, glide, sent))
            case .leftMouseDragged: MacTrial.line(String(format: "D %.1f %.1f %.1f", at, event.locationInWindow.x, sent))
            default: MacTrial.line(String(format: "C %.1f ", at) + (event.type == .leftMouseDown ? "down" : "up") + String(format: " %.1f", sent))
            }
        }
    }

    /// Trial only: the host of a page, which says when it lays itself out, for how long, and where its feed stands then.
    final class PageHost<Page: View>: NSHostingView<Page> {
        private weak var feed: NSScrollView?

        override func layout() {
            let began = MacTrial.now
            MacTrial.line(String(format: "L %.2f begins %.1f wide", began, frame.width))
            super.layout()
            if feed == nil { feed = Self.scroll(in: self) }
            let clip = feed?.contentView.bounds ?? .zero
            MacTrial.line(
                String(
                    format: "L %.2f ends, took %.2f, %@, y %.1f of %.1f, page %.1fx%.1f", MacTrial.now, MacTrial.now - began, needsLayout ? "again" : "done",
                    clip.minY, feed?.documentView?.frame.height ?? 0, clip.width, clip.height))
        }

        private static func scroll(in view: NSView) -> NSScrollView? {
            for one in view.subviews {
                if let found = one as? NSScrollView, found.documentView.map({ $0.frame.height > 300 }) == true { return found }
                if let found = scroll(in: one) { return found }
            }
            return nil
        }
    }

    /// Trial only, word `old`: without the repair.
    @MainActor
    func without(_ word: String) -> Bool { MacTrial.words.contains(word) }
#else
    @MainActor
    func without(_ word: String) -> Bool { false }
#endif

/// A line in the trial's log, with the time.
@MainActor
func logged(_ kind: String, _ words: @autoclosure () -> String) {
    #if os(macOS)
        if MacTrial.logs { MacTrial.line(String(format: "%@ %.2f ", kind, MacTrial.now) + words()) }
    #endif
}

/// Counts in the trial's log that something was built in this turn of the main thread.
@MainActor
func noted(_ what: String) {
    #if os(macOS)
        MacTrial.note(what)
    #endif
}
