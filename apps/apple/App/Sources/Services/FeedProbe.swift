import Foundation
import QuartzCore

/// For a look at the movement by hand, never merged: writes where the page stands in each picture, and plays a drag.
final class FeedProbe: @unchecked Sendable {
    static let shared = FeedProbe()
    static let on = ProcessInfo.processInfo.environment["FEED_PROBE"] != nil
    static let drags = ProcessInfo.processInfo.environment["FEED_PROBE_DRAG"].flatMap(Double.init)
    static let twice = ProcessInfo.processInfo.environment["FEED_PROBE_TWICE"].flatMap(Double.init)
    /// Says how wide the sidebar is, and gives it the width it is handed first.
    @MainActor static var side: ((CGFloat?) -> CGFloat)?

    private let lock = NSLock()
    private var lines: [String] = []
    private let begun = CACurrentMediaTime()
    private let file = FileManager.default.temporaryDirectory.appendingPathComponent("feed-probe.txt")

    func note(_ what: String) {
        guard Self.on else { return }
        lock.lock()
        defer { lock.unlock() }
        if lines.isEmpty { NSLog("feed-probe writes to %@", file.path) }
        lines.append(String(format: "%9.4f  ", CACurrentMediaTime() - begun) + what)
    }

    func writes() {
        guard Self.on else { return }
        lock.lock()
        defer { lock.unlock() }
        try? lines.joined(separator: "\n").write(to: file, atomically: true, encoding: .utf8)
    }
}

extension FeedStand {
    var probed: String {
        #if os(iOS)
            "page \(scroll?.contentOffset.y ?? -1) feed \(scroll?.contentSize.height ?? -1)"
        #else
            "page \(scroll?.contentView.bounds.minY ?? -1) feed \(scroll?.documentView?.frame.height ?? -1)"
        #endif
    }
}
