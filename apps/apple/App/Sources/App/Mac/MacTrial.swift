#if os(macOS)
    import AppKit

    /// Trial only, never merged. ZEUS_TRIAL is a list of words with commas: `log` writes what each long turn of the main
    /// thread built while a page scrolls, `no-glass` and `plain` take the glass of the box and the rows' own drawing away.
    @MainActor
    enum MacTrial {
        nonisolated static let words = Set((ProcessInfo.processInfo.environment["ZEUS_TRIAL"] ?? "").split(separator: ",").map(String.init))
        private static var began = 0.0
        private static var notes: [String: Int] = [:]
        private static var lines: [String] = []
        private static var scrolled = 0.0
        private static var file: URL { FileManager.default.temporaryDirectory.appending(path: "zeus-trial.log") }
        private static var now: Double { ProcessInfo.processInfo.systemUptime * 1000 }

        static func starts() {
            guard words.contains("log") else { return }
            print("ZEUS_TRIAL log: \(file.path)")
            try? "".write(to: file, atomically: true, encoding: .utf8)
            NotificationCenter.default.addObserver(forName: NSScrollView.didLiveScrollNotification, object: nil, queue: nil) { _ in
                MainActor.assumeIsolated {
                    scrolled = now
                    note("step")
                }
            }
            let after = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.afterWaiting.rawValue, true, -2_000_001) { _, _ in
                MainActor.assumeIsolated { (began, notes) = (now, [:]) }
            }
            let before = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.beforeWaiting.rawValue, true, .max) { _, _ in
                MainActor.assumeIsolated { ends() }
            }
            for one in [after, before] { CFRunLoopAddObserver(CFRunLoopGetMain(), one, .commonModes) }
        }

        static func note(_ what: String) { notes[what, default: 0] += 1 }

        private static func ends() {
            let took = now - began
            if now - scrolled < 300 {
                let built = notes.sorted { $0.key < $1.key }.map { "\($0.key)x\($0.value)" }.joined(separator: " ")
                lines.append(String(format: "%.1f %.1f ", began, took) + built)
            } else if !lines.isEmpty {
                let all = lines.joined(separator: "\n") + "\n"
                lines = []
                if let to = try? FileHandle(forWritingTo: file) {
                    _ = try? to.seekToEnd()
                    try? to.write(contentsOf: Data(all.utf8))
                    try? to.close()
                }
            }
        }
    }
#endif
