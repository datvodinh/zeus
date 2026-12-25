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
                        stand.leaving?.comes(to: scroll, over: inner)
                        stand.leaving = nil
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
        private let cover = UIView()
        private var watch: NSKeyValueObservation?

        struct Leaving {
            let glide: Glide
            let picture: UIView
            let travel: CGFloat
            let ground: UIColor

            @MainActor func comes(to scroll: UIScrollView, over content: UIView) {
                glide.runs(picture, in: scroll, over: content, by: travel, ground: ground)
            }
        }

        static func follows(_ stand: FeedStand, left: CGFloat, by: CGFloat, moves: Bool) -> Bool {
            guard let scroll = stand.scroll, let content = stand.content, scroll.window != nil else { return false }
            let at = scroll.contentOffset
            let exact = end(of: scroll) - at.y
            let go = abs(exact - left) < 1 ? exact : left
            Trial.note("ui h\(Int(scroll.contentSize.height)) t\(Int(scroll.adjustedContentInset.top)) b\(Int(scroll.adjustedContentInset.bottom)) y\(Int(at.y)) c\(Int(content.frame.minY)) exact\(Int(exact)) go\(moves ? Int(go) : 0) by\(Int(by))")
            if moves, abs(go) > 0.1 {
                UIView.performWithoutAnimation { scroll.setContentOffset(CGPoint(x: at.x, y: at.y + go), animated: false) }
            }
            if abs(by) > 0.1, !UIAccessibility.isReduceMotionEnabled { content.layer.add(way(by, seconds: 0.344), forKey: nil) }
            return true
        }

        static func toEnd(_ stand: FeedStand, over ground: Color, jump: (() -> Void)?) -> Bool {
            guard let scroll = stand.scroll, let content = stand.content, let leaving = leaves(stand, over: ground) else { return false }
            if let jump { jump() } else { scroll.setContentOffset(CGPoint(x: scroll.contentOffset.x, y: end(of: scroll)), animated: false) }
            leaving.comes(to: scroll, over: content)
            return true
        }

        static func leaves(_ stand: FeedStand, over ground: Color) -> Leaving? {
            guard let scroll = stand.scroll, let content = stand.content, scroll.window != nil else { return nil }
            let seen = scroll.bounds
            let shown = scroll.convert(seen, to: content).intersection(content.bounds)
            guard !shown.isNull, let picture = content.resizableSnapshotView(from: shown, afterScreenUpdates: false, withCapInsets: .zero) else { return nil }
            picture.frame = content.convert(shown, to: scroll).offsetBy(dx: -seen.minX, dy: -seen.minY)
            let far = end(of: scroll) - seen.minY
            guard far > 1 else { return nil }
            stand.glide?.lands()
            let glide = Glide()
            stand.glide = glide
            return Leaving(glide: glide, picture: picture, travel: min(far, seen.height), ground: UIColor(ground))
        }

        private func runs(_ picture: UIView, in scroll: UIScrollView, over content: UIView, by travel: CGFloat, ground: UIColor) {
            let still = UIAccessibility.isReduceMotionEnabled
            let above = still ? 0 : travel
            cover.isUserInteractionEnabled = false
            cover.clipsToBounds = true
            cover.backgroundColor = ground
            let wide = max(scroll.bounds.width, picture.frame.maxX)
            cover.frame = CGRect(x: 0, y: scroll.contentOffset.y - above, width: wide, height: still ? max(scroll.bounds.height, travel) : travel)
            cover.addSubview(picture)
            scroll.insertSubview(cover, aboveSubview: content)
            watch = scroll.observe(\.contentOffset) { [weak cover] scroll, _ in
                MainActor.assumeIsolated { cover?.frame.origin.y = scroll.contentOffset.y - above }
            }
            CATransaction.begin()
            CATransaction.setCompletionBlock { [self] in MainActor.assumeIsolated { lands() } }
            if still {
                let fade = CABasicAnimation(keyPath: "opacity")
                fade.fromValue = 1
                fade.toValue = 0
                fade.duration = 0.2
                cover.layer.opacity = 0
                cover.layer.add(fade, forKey: "glide")
            } else {
                let move = Self.way(travel, seconds: 0.46)
                content.layer.add(move, forKey: "glide")
                cover.layer.add(move, forKey: "glide")
            }
            CATransaction.commit()
        }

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

            init(_ stand: FeedStand) {
                self.stand = stand
                super.init(frame: .zero)
            }

            required init?(coder: NSCoder) { nil }

            override func hitTest(_ point: NSPoint) -> NSView? { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                if let scroll = enclosingScrollView { stand.scroll = scroll }
            }
        }
    }

    @MainActor
    final class Glide {
        private final class Flipped: NSView {
            override var isFlipped: Bool { true }

            override func hitTest(_ point: NSPoint) -> NSView? { nil }
        }

        private let room = Flipped(frame: .zero)

        static func toEnd(_ stand: FeedStand, over ground: Color, jump: (() -> Void)?) -> Bool {
            guard let scroll = stand.scroll, scroll.window != nil, let content = scroll.documentView, let moves = content.layer else { return false }
            let clip = scroll.contentView
            let seen = clip.bounds
            let end = clip.constrainBoundsRect(seen.offsetBy(dx: 0, dy: content.frame.maxY)).minY
            let shown = content.convert(seen, from: clip).intersection(content.bounds)
            guard clip.isFlipped, end - seen.minY > 1, !shown.isEmpty, let drawn = content.bitmapImageRepForCachingDisplay(in: shown) else { return false }
            content.cacheDisplay(in: shown, to: drawn)
            let picture = NSImage(size: shown.size)
            picture.addRepresentation(drawn)
            let old = NSImageView(image: picture)
            old.frame = content.convert(shown, to: clip).offsetBy(dx: -seen.minX, dy: -seen.minY)
            stand.glide?.lands()
            if let jump {
                jump()
            } else {
                clip.scroll(to: NSPoint(x: seen.minX, y: end))
                scroll.reflectScrolledClipView(clip)
            }
            let glide = Glide()
            stand.glide = glide
            glide.runs(old, in: scroll, moving: moves, by: min(end - seen.minY, seen.height), ground: ground)
            return true
        }

        private func runs(_ old: NSView, in scroll: NSScrollView, moving content: CALayer, by travel: CGFloat, ground: Color) {
            let still = NSWorkspace.shared.accessibilityDisplayShouldReduceMotion
            room.frame = scroll.contentView.frame
            room.clipsToBounds = true
            let cover = Flipped(frame: NSRect(x: 0, y: still ? 0 : -travel, width: room.frame.width, height: still ? room.frame.height : travel))
            cover.clipsToBounds = true
            cover.wantsLayer = true
            scroll.effectiveAppearance.performAsCurrentDrawingAppearance { cover.layer?.backgroundColor = NSColor(ground).cgColor }
            cover.addSubview(old)
            room.addSubview(cover)
            scroll.addSubview(room, positioned: .above, relativeTo: scroll.contentView)
            CATransaction.begin()
            CATransaction.setCompletionBlock { [self] in MainActor.assumeIsolated { lands() } }
            if still {
                let fade = CABasicAnimation(keyPath: "opacity")
                fade.fromValue = 1
                fade.toValue = 0
                fade.duration = 0.2
                cover.layer?.opacity = 0
                cover.layer?.add(fade, forKey: "glide")
            } else {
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
    }
#endif
