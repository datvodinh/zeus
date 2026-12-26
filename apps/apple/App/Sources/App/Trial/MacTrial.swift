#if os(macOS)
    import AppKit
    import DesignSystem
    import SwiftUI

    /// Trial only, never merged. ZEUS_TRIAL is a list of words with commas: `log` writes what the main thread and the pointer
    /// did, `bench` scrolls the open chat and writes a table, `beat` and `link` are in `MacBeat`.
    /// `dock`, `bars`, `shade`, `ring`, `shadow`, `cut`, `brief` and `group` each leave out a part of what the window draws.
    @MainActor
    @Observable
    final class MacTrial {
        static let shared = MacTrial()
        nonisolated static let words = Set((ProcessInfo.processInfo.environment["ZEUS_TRIAL"] ?? "").split(separator: ",").map(String.init))

        struct Turn {
            let began: Double
            let took: Double
            let notes: [String: Int]
        }

        /// What is left out now. A bench changes it, and then builds the chat anew.
        private(set) var off = MacTrial.words
        private(set) var round = 0

        private(set) static var turns: [Turn] = []
        static var keeps = false
        private static var began = 0.0
        private static var notes: [String: Int] = [:]
        private static var lines: [String] = []
        private static var hot = 0.0

        static var now: Double { ProcessInfo.processInfo.systemUptime * 1000 }

        static func file(_ name: String) -> URL { FileManager.default.temporaryDirectory.appending(path: name) }

        func leaves(out: Set<String>) {
            off = out
            Self.tells(out)
            round += 1
        }

        /// The parts of the design system are not told by `without`.
        private static func tells(_ out: Set<String>) {
            CardTrial.bare = out.contains("cards")
            CardTrial.ring = !out.contains("ring")
            CardTrial.shadow = !out.contains("shadow")
            CardTrial.cut = !out.contains("cut")
            LightTrial.heavy = out.contains("heavy")
        }

        static func starts() {
            tells(words)
            guard !words.isDisjoint(with: ["log", "bench"]) else { return }
            if words.contains("log") {
                print("ZEUS_TRIAL log: \(file("zeus-trial.log").path)")
                try? "".write(to: file("zeus-trial.log"), atomically: true, encoding: .utf8)
                TrialEars.shared.listens()
                MacLaunch.watches()
            }
            let after = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.afterWaiting.rawValue, true, -2_000_001) { _, _ in
                MainActor.assumeIsolated { (began, notes) = (now, [:]) }
            }
            let before = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.beforeWaiting.rawValue, true, .max) { _, _ in
                MainActor.assumeIsolated { ends() }
            }
            for one in [after, before] { CFRunLoopAddObserver(CFRunLoopGetMain(), one, .commonModes) }
            if words.contains("bench") { MacBench.shared.starts() }
        }

        /// The log goes on for so long after the last thing that happened to a page.
        static func warms(_ ms: Double) { hot = max(hot, now + ms) }

        static func line(_ words: String) { if now < hot { lines.append(words) } }

        static func note(_ what: String) { notes[what, default: 0] += 1 }

        private static func ends() {
            let took = now - began
            if keeps { turns.append(Turn(began: began, took: took, notes: notes)) }
            guard words.contains("log") else { return }
            if now < hot {
                let built = notes.sorted { $0.key < $1.key }.map { "\($0.key)x\($0.value)" }.joined(separator: " ")
                lines.append(String(format: "T %.1f %.1f ", began, took) + built)
            } else if !lines.isEmpty {
                writes(lines, to: "zeus-trial.log")
                lines = []
            }
        }

        static func forgets() { turns = [] }

        static func writes(_ lines: [String], to name: String) {
            let url = file(name)
            if !FileManager.default.fileExists(atPath: url.path) { try? "".write(to: url, atomically: true, encoding: .utf8) }
            guard let to = try? FileHandle(forWritingTo: url) else { return }
            _ = try? to.seekToEnd()
            try? to.write(contentsOf: Data((lines.joined(separator: "\n") + "\n").utf8))
            try? to.close()
        }
    }

    /// Writes every wheel event, every step of a page and every click into the log.
    @MainActor
    private final class TrialEars: NSObject {
        static let shared = TrialEars()

        func listens() {
            let center = NotificationCenter.default
            center.addObserver(self, selector: #selector(steps), name: NSScrollView.didLiveScrollNotification, object: nil)
            center.addObserver(self, selector: #selector(starts), name: NSScrollView.willStartLiveScrollNotification, object: nil)
            center.addObserver(self, selector: #selector(ends), name: NSScrollView.didEndLiveScrollNotification, object: nil)
            NSEvent.addLocalMonitorForEvents(matching: [.scrollWheel, .leftMouseDown, .leftMouseUp]) { event in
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

        @objc private func starts() { MacTrial.line(String(format: "L %.1f starts", MacTrial.now)) }

        @objc private func ends() { MacTrial.line(String(format: "L %.1f ends", MacTrial.now)) }

        private func hears(_ event: NSEvent) {
            if event.type == .scrollWheel {
                MacTrial.warms(1200)
                let (phase, glide) = (Int(event.phase.rawValue), Int(event.momentumPhase.rawValue))
                MacTrial.line(String(format: "E %.1f %.2f %d %d %.1f", MacTrial.now, event.scrollingDeltaY, phase, glide, event.timestamp * 1000))
            } else {
                MacTrial.warms(700)
                MacTrial.line(String(format: "C %.1f ", MacTrial.now) + (event.type == .leftMouseDown ? "down" : "up"))
            }
        }
    }

    @MainActor
    func without(_ word: String) -> Bool { MacTrial.shared.off.contains(word) }
#else
    @MainActor
    func without(_ word: String) -> Bool { false }
#endif

/// Counts in the trial's log that something was built in this turn of the main thread.
@MainActor
func noted(_ what: String) {
    #if os(macOS)
        MacTrial.note(what)
    #endif
}
