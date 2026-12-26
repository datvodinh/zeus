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
        static func watch(_ scroll: NSScrollView) {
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

/// Something at the end of a feed whose height changes twice within a few frames, over and over.
struct Twice: View {
    let stand: FeedStand
    @State private var high: CGFloat = 0

    var body: some View {
        #if os(macOS)
            if FeedLog.set("FEED_TWICE") { Color.clear.frame(height: high).task { await runs() } }
        #endif
    }

    #if os(macOS)
        private func runs() async {
            high = 200
            try? await Task.sleep(for: .seconds(4))
            let pairs: [(CGFloat, CGFloat)] = [(37, 41), (120, 60), (-37, 90), (60, -20), (-60, -41)]
            for (first, second) in pairs {
                for wait in [1, 4, 8, 16, 24, 40] {
                    FeedLog.say("twice \(first) then \(second) after \(wait)")
                    high += first
                    try? await Task.sleep(for: .milliseconds(wait))
                    high += second
                    for after in [40, 160, 500] {
                        try? await Task.sleep(for: .milliseconds(after))
                        FeedLog.say("twice left \(stand.scroll.map { Glide.left(in: $0) } ?? -1), SwiftUI says \(stand.left), ends \(stand.ends)")
                    }
                }
            }
            FeedLog.say("twice is over")
        }
    #endif
}
