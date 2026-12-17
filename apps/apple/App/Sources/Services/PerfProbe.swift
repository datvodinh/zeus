import Foundation
import SwiftUI

#if DEBUG && os(iOS)
    import UIKit
    import UIKit.UIGestureRecognizerSubclass

    /// Scratch, for the performance audit: every frame's gap, every touch and how often each view's body runs,
    /// written to Documents/perf.log for the run to collect.
    @MainActor
    final class PerfProbe {
        static let shared = PerfProbe()
        static let on = ProcessInfo.processInfo.environment["E2E_BROKER_URL"] != nil

        private var link: CADisplayLink?
        private var lastFrame = 0.0
        private var hits: [String: Int] = [:]
        private var spent: [String: Double] = [:]
        private var buffer = ""
        private var frames = 0
        private var handle: FileHandle?
        private var watched = false

        func begin() {
            guard Self.on, link == nil else { return }
            let url = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0].appendingPathComponent("perf.log")
            FileManager.default.createFile(atPath: url.path, contents: nil)
            handle = try? FileHandle(forWritingTo: url)
            let l = CADisplayLink(target: PerfTicker(self), selector: #selector(PerfTicker.tick(_:)))
            l.add(to: .main, forMode: .common)
            link = l
            #if arch(arm64)
                PerfStalls.shared.begin()
            #endif
            PerfVariant.shared.cycle()
        }

        private static func ms() -> Int { Int(Date().timeIntervalSince1970 * 1000) }

        func hit(_ name: String) {
            guard link != nil else { return }
            hits[name, default: 0] += 1
        }

        func add(_ name: String, _ seconds: Double) {
            guard link != nil else { return }
            spent[name, default: 0] += seconds * 1000
        }

        func note(_ what: String) {
            guard link != nil else { return }
            buffer += "\(Self.ms()) N \(what)\n"
        }

        fileprivate func tick(_ l: CADisplayLink) {
            let now = l.timestamp
            let gap = lastFrame == 0 ? 0 : (now - lastFrame) * 1000
            lastFrame = now
            let late = (CACurrentMediaTime() - l.timestamp) * 1000
            buffer += "\(Self.ms()) F \(String(format: "%.1f", gap)) \(String(format: "%.1f", late))\n"
            #if arch(arm64)
                PerfStalls.shared.alive()
                for s in PerfStalls.shared.drain() { buffer += s + "\n" }
            #endif
            if !hits.isEmpty || !spent.isEmpty {
                let h = hits.sorted { $0.key < $1.key }.map { "\($0.key)=\($0.value)" }.joined(separator: ",")
                let s = spent.sorted { $0.key < $1.key }.map { "\($0.key)=\(String(format: "%.2f", $0.value))" }.joined(separator: ",")
                buffer += "\(Self.ms()) B \(h) | \(s)\n"
                hits.removeAll(keepingCapacity: true)
                spent.removeAll(keepingCapacity: true)
            }
            frames += 1
            if frames % 20 == 0 {
                if let d = buffer.data(using: .utf8) { handle?.write(d) }
                buffer = ""
            }
            if !watched, let w = UIApplication.shared.connectedScenes.compactMap({ ($0 as? UIWindowScene)?.keyWindow }).first {
                watched = true
                w.addGestureRecognizer(PerfTouches(target: nil, action: nil))
            }
        }
    }

    private final class PerfTicker: NSObject {
        weak var probe: PerfProbe?
        init(_ p: PerfProbe) { probe = p }
        @MainActor @objc func tick(_ l: CADisplayLink) { probe?.tick(l) }
    }

    /// Never recognizes: it only notes when a finger goes down and comes up.
    private final class PerfTouches: UIGestureRecognizer {
        override init(target: Any?, action: Selector?) {
            super.init(target: target, action: action)
            cancelsTouchesInView = false
            delaysTouchesBegan = false
            delaysTouchesEnded = false
        }

        override func touchesBegan(_ touches: Set<UITouch>, with event: UIEvent) {
            PerfProbe.shared.note("down")
        }

        override func touchesEnded(_ touches: Set<UITouch>, with event: UIEvent) {
            PerfProbe.shared.note("up")
            state = .failed
        }

        override func touchesCancelled(_ touches: Set<UITouch>, with event: UIEvent) {
            PerfProbe.shared.note("cancel")
            state = .failed
        }
    }
#endif

/// Scratch hooks for the performance audit: nothing outside a test run.
@MainActor
enum Perf {
    static func hit(_ name: String) {
        #if DEBUG && os(iOS)
            PerfProbe.shared.hit(name)
        #endif
    }

    static func note(_ what: String) {
        #if DEBUG && os(iOS)
            PerfProbe.shared.note(what)
        #endif
    }

    static func now() -> Double { CFAbsoluteTimeGetCurrent() }

    static func spent(_ name: String, since t0: Double) {
        #if DEBUG && os(iOS)
            PerfProbe.shared.add(name, CFAbsoluteTimeGetCurrent() - t0)
        #endif
    }
}

/// Scratch: which way the thread icon pulses, changed every six seconds so one run compares them all.
@MainActor
@Observable
final class PerfVariant {
    static let shared = PerfVariant()
    var kind = 0
    @ObservationIgnored private var timer: Timer?

    func cycle() {
        guard timer == nil else { return }
        timer = Timer.scheduledTimer(withTimeInterval: 6, repeats: true) { _ in
            Task { @MainActor in
                let v = PerfVariant.shared
                v.kind = (v.kind + 1) % 5
                Perf.note("variant \(v.kind)")
            }
        }
    }
}
