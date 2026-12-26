import Foundation
import SwiftUI

#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

@MainActor
enum FeedLog {
    private static let began = ContinuousClock.now

    static func say(_ words: @autoclosure () -> String) {
        let ms = Int((ContinuousClock.now - began) / .milliseconds(1))
        FileHandle.standardError.write(Data("[feed \(ms)] \(words())\n".utf8))
    }

    static let old = UserDefaults.standard.bool(forKey: "feedOld")
    static let asks = UserDefaults.standard.bool(forKey: "feedAsk")

    static func set(_ name: String) -> Bool { ProcessInfo.processInfo.environment[name] != nil }

    #if os(iOS)
        private static var watches: [NSKeyValueObservation] = []

        static func watch(_ scroll: UIScrollView) {
            let says: @MainActor @Sendable (String) -> Void = { [weak scroll] what in
                guard let scroll else { return }
                let low = scroll.adjustedContentInset.bottom
                FeedLog.say("\(what) y \(scroll.contentOffset.y) of \(scroll.contentSize.height) low \(low) high \(scroll.bounds.height)")
            }
            watches = [
                scroll.observe(\.contentOffset) { _, _ in MainActor.assumeIsolated { says("clip") } },
                scroll.observe(\.contentSize) { _, _ in MainActor.assumeIsolated { says("doc") } },
            ]
        }
    #else
        private static weak var watched: NSScrollView?

        static func watch(_ scroll: NSScrollView) {
            guard watched !== scroll else { return }
            watched = scroll
            scroll.contentView.postsBoundsChangedNotifications = true
            scroll.documentView?.postsFrameChangedNotifications = true
            let says: @MainActor @Sendable (String) -> Void = { [weak scroll] what in
                guard let scroll else { return }
                FeedLog.say("\(what) y \(scroll.contentView.bounds.minY) of \(scroll.documentView?.frame.height ?? 0)")
            }
            NotificationCenter.default.addObserver(forName: NSView.boundsDidChangeNotification, object: scroll.contentView, queue: nil) { _ in
                MainActor.assumeIsolated { says("clip") }
            }
            NotificationCenter.default.addObserver(forName: NSView.frameDidChangeNotification, object: scroll.documentView, queue: nil) { _ in
                MainActor.assumeIsolated { says("doc") }
            }
            guard set("FEED_PAGEUP") else { return }
            Task { @MainActor [weak scroll] in
                for turn in 1...4 {
                    try? await Task.sleep(for: .seconds(2))
                    FeedLog.say("page up \(turn)")
                    scroll?.pageUp(nil)
                }
            }
        }
    #endif
}

