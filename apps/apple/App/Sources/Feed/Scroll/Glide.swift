import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit

    struct ScrollHook: UIViewRepresentable {
        let stand: FeedStand

        func makeUIView(context: Context) -> Hook { Hook(stand) }

        func updateUIView(_ view: Hook, context: Context) {}

        final class Hook: UIView {
            private let stand: FeedStand

            init(_ stand: FeedStand) {
                self.stand = stand
                super.init(frame: .zero)
                isUserInteractionEnabled = false
            }

            required init?(coder: NSCoder) { nil }

            override func didMoveToWindow() {
                super.didMoveToWindow()
                var inner: UIView = self
                while let outer = inner.superview {
                    if let scroll = outer as? UIScrollView {
                        stand.scroll = scroll
                        stand.content = inner
                        FeedLog.watch(scroll)
                        return
                    }
                    inner = outer
                }
            }
        }
    }

    /// Moves a feed on a phone or an iPad. The scroll view stands at its new place at once and Core Animation draws the
    /// way there, so a second change on the way adds its own movement and the first keeps its pace.
    @MainActor
    final class Glide {
        private let travel: CGFloat
        private let cover = UIView()
        private var above: CGFloat = 0
        private var watch: NSKeyValueObservation?

        /// Takes a feed the rest of the way to its end when the box or the keyboard under it moved. The system has done all
        /// of it by then, unless the feed stood a little above its end.
        static func follows(_ stand: FeedStand, left: CGFloat) -> Bool {
            guard let scroll = stand.scroll, let content = stand.content, scroll.window != nil else { return false }
            let at = scroll.contentOffset
            let exact = end(of: scroll) - at.y
            let by = abs(exact - left) < 1 ? exact : left
            guard abs(by) > 0.1 else { return true }
            UIView.performWithoutAnimation { scroll.setContentOffset(CGPoint(x: at.x, y: at.y + by), animated: false) }
            if !UIAccessibility.isReduceMotionEnabled { content.layer.add(way(by, seconds: 0.344), forKey: nil) }
            return true
        }

        /// Holds a picture of the feed over it while it looks for its end. Nil when it stands there already.
        init?(_ stand: FeedStand, over ground: Color) {
            guard let scroll = stand.scroll, let content = stand.content, scroll.window != nil else { return nil }
            let seen = scroll.bounds
            let far = Self.end(of: scroll) - seen.minY
            let shown = scroll.convert(seen, to: content).intersection(content.bounds)
            guard far > 1, !shown.isNull, let picture = content.resizableSnapshotView(from: shown, afterScreenUpdates: false, withCapInsets: .zero)
            else { return nil }
            travel = min(far, seen.height)
            stand.glide?.lands()
            stand.glide = self
            picture.frame = content.convert(shown, to: scroll).offsetBy(dx: -seen.minX, dy: -seen.minY)
            cover.isUserInteractionEnabled = false
            cover.clipsToBounds = true
            cover.backgroundColor = UIColor(ground)
            cover.frame = seen
            cover.addSubview(picture)
            scroll.insertSubview(cover, aboveSubview: content)
            watch = scroll.observe(\.contentOffset) { [weak self] scroll, _ in MainActor.assumeIsolated { self?.keeps(scroll) } }
        }

        /// The feed stands at its end: the picture leaves upward and the end comes in under it.
        func runs(_ stand: FeedStand) {
            guard cover.superview != nil, let scroll = stand.scroll, let content = stand.content else { return }
            CATransaction.begin()
            CATransaction.setCompletionBlock { [self] in MainActor.assumeIsolated { lands() } }
            if UIAccessibility.isReduceMotionEnabled {
                let fade = CABasicAnimation(keyPath: "opacity")
                fade.fromValue = 1
                fade.toValue = 0
                fade.duration = 0.2
                cover.layer.opacity = 0
                cover.layer.add(fade, forKey: "glide")
            } else {
                above = travel
                cover.frame.size.height = travel
                keeps(scroll)
                let move = Self.way(travel, seconds: 0.46)
                content.layer.add(move, forKey: "glide")
                cover.layer.add(move, forKey: "glide")
            }
            CATransaction.commit()
        }

        private func keeps(_ scroll: UIScrollView) { cover.frame.origin.y = scroll.contentOffset.y - above }

        private func lands() {
            watch = nil
            cover.removeFromSuperview()
        }

        private static func end(of scroll: UIScrollView) -> CGFloat {
            max(-scroll.adjustedContentInset.top, scroll.contentSize.height + scroll.adjustedContentInset.bottom - scroll.bounds.height)
        }

        private static func way(_ by: CGFloat, seconds: Double) -> CAAnimation {
            let move = CASpringAnimation(perceptualDuration: seconds, bounce: 0)
            move.keyPath = "position.y"
            move.isAdditive = true
            move.fromValue = by
            move.toValue = 0
            move.duration = move.settlingDuration
            return move
        }
    }
#else
    import AppKit
    import QuartzCore

    struct ScrollHook: NSViewRepresentable {
        let stand: FeedStand

        func makeNSView(context: Context) -> Hook { Hook(stand) }

        func updateNSView(_ view: Hook, context: Context) {}

        final class Hook: NSView {
            private let stand: FeedStand
            private weak var feed: NSView?
            private var was = (at: CGFloat.zero, high: CGFloat.zero)

            init(_ stand: FeedStand) {
                self.stand = stand
                super.init(frame: .zero)
            }

            required init?(coder: NSCoder) { nil }

            override func hitTest(_ point: NSPoint) -> NSView? { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                guard let scroll = enclosingScrollView else { return }
                stand.scroll = scroll
                guard let now = scroll.documentView, now !== feed else { return }
                feed = now
                FeedLog.watch(scroll)
                now.postsFrameChangedNotifications = true
                scroll.contentView.postsBoundsChangedNotifications = true
                NotificationCenter.default.addObserver(self, selector: #selector(grew), name: NSView.frameDidChangeNotification, object: now)
                NotificationCenter.default.addObserver(self, selector: #selector(moved), name: NSView.boundsDidChangeNotification, object: scroll.contentView)
            }

            override func layout() {
                super.layout()
                stand.keeps()
            }

            @objc private func grew() { needsLayout = true }

            /// The page went up though the feed kept its height: that was you. SwiftUI says so only after a layout.
            @objc private func moved() {
                guard let scroll = stand.scroll, let feed else { return }
                let now = (at: scroll.contentView.bounds.minY, high: feed.frame.height)
                if now.high == was.high, now.at < was.at - 1, Glide.left(in: scroll) > 2 { stand.leaves() }
                was = now
            }
        }
    }

    @MainActor
    final class Glide {
        private final class Flipped: NSView {
            override var isFlipped: Bool { true }

            override func hitTest(_ point: NSPoint) -> NSView? { nil }
        }

        private let travel: CGFloat
        private let room = Flipped(frame: .zero)
        private let cover = Flipped(frame: .zero)

        /// Holds a picture of the feed over it while it looks for its end. Nil when it stands there already.
        init?(_ stand: FeedStand, over ground: Color) {
            guard let scroll = stand.scroll, scroll.window != nil, let content = scroll.documentView else { return nil }
            let clip = scroll.contentView
            let seen = clip.bounds
            let far = Self.left(in: scroll)
            let shown = content.convert(seen, from: clip).intersection(content.bounds)
            guard clip.isFlipped, far > 1, !shown.isEmpty, let drawn = content.bitmapImageRepForCachingDisplay(in: shown) else { return nil }
            content.cacheDisplay(in: shown, to: drawn)
            let picture = NSImage(size: shown.size)
            picture.addRepresentation(drawn)
            let old = NSImageView(image: picture)
            old.frame = content.convert(shown, to: clip).offsetBy(dx: -seen.minX, dy: -seen.minY)
            travel = min(far, seen.height)
            stand.glide?.lands()
            stand.glide = self
            room.frame = clip.frame
            room.clipsToBounds = true
            cover.frame = room.bounds
            cover.clipsToBounds = true
            cover.wantsLayer = true
            scroll.effectiveAppearance.performAsCurrentDrawingAppearance { cover.layer?.backgroundColor = NSColor(ground).cgColor }
            cover.addSubview(old)
            room.addSubview(cover)
            scroll.addSubview(room, positioned: .above, relativeTo: clip)
        }

        /// The feed stands at its end: the picture leaves upward and the end comes in under it.
        func runs(_ stand: FeedStand) {
            guard room.superview != nil, let content = stand.scroll?.documentView?.layer else { return }
            CATransaction.begin()
            CATransaction.setCompletionBlock { [self] in MainActor.assumeIsolated { lands() } }
            if NSWorkspace.shared.accessibilityDisplayShouldReduceMotion {
                let fade = CABasicAnimation(keyPath: "opacity")
                fade.fromValue = 1
                fade.toValue = 0
                fade.duration = 0.2
                cover.layer?.opacity = 0
                cover.layer?.add(fade, forKey: "glide")
            } else {
                cover.frame = NSRect(x: 0, y: -travel, width: room.frame.width, height: travel)
                let move = CASpringAnimation(perceptualDuration: 0.46, bounce: 0)
                move.keyPath = "position.y"
                move.isAdditive = true
                move.fromValue = travel
                move.toValue = 0
                move.duration = move.settlingDuration
                content.add(move, forKey: "glide")
                cover.layer?.add(move, forKey: "glide")
            }
            CATransaction.commit()
        }

        private func lands() { room.removeFromSuperview() }

        /// How far a feed can still scroll down.
        static func left(in scroll: NSScrollView) -> CGFloat {
            let clip = scroll.contentView
            let end = clip.constrainBoundsRect(clip.bounds.offsetBy(dx: 0, dy: scroll.documentView?.frame.maxY ?? 0))
            return end.minY - clip.bounds.minY
        }
    }
#endif
