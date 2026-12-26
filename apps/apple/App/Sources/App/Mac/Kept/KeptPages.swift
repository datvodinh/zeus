#if os(macOS)
    import AppRules
    import DesignSystem
    import QuartzCore
    import SwiftUI

    /// A page that stays as it was while you are elsewhere, so going back to it builds nothing.
    @MainActor
    protocol KeptPage: View {
        var id: String { get }
        var around: Around { get set }
        /// Whether it has a ground of its own. The page of before shows through one that has none, so nothing fades there.
        static var covers: Bool { get }
    }

    /// The pages you were in last, each in a view of its own. Only the one you are in is in the window. The others keep all
    /// they drew and take no work, and a page you go back to is there in the next picture.
    @MainActor
    final class KeptPages<Page: KeptPage> {
        private static var leaves: String { "leaves" }

        @MainActor
        private final class One {
            private(set) var page: Page
            let host: NSHostingView<Page>
            /// A page says Today and Yesterday, so one from another day is made anew.
            let day: Date

            init(_ page: Page, on day: Date) {
                self.page = page
                self.day = day
                host = NSHostingView(rootView: page)
                host.sizingOptions = []
                host.safeAreaRegions = []
            }

            func takes(_ next: Page) {
                page = next
                host.rootView = next
            }
        }

        private var last = LastPages<String>()
        private var all: [String: One] = [:]

        func shows(_ next: Page, in room: Room, from: CGFloat) {
            noted("kept-shows")
            MacLaunch.says("shows \(next.id), room \(room.bounds.size), top \(next.around.top) bottom \(next.around.bottom), \(next.around.phase)")
            let (old, today) = (room.front, Calendar.current.startOfDay(for: Date()))
            last.forgets { all[$0]?.page.around.client !== next.around.client || all[$0]?.day != today }
            last.goes(to: next.id)
            guard let one = all[next.id], one.page.around.client === next.around.client, one.day == today || one.host === old else {
                let new = One(next, on: today)
                all[next.id] = new
                opens(new.host, under: old, in: room, from: from)
                return
            }
            if one.host !== old || one.host.superview !== room {
                one.takes(next)
                returns(one.host, in: room)
            } else if !next.around.looks(like: one.page.around) {
                var next = next
                next.around.since = one.page.around.since
                one.takes(next)
            }
        }

        /// A covered room goes on showing its page, which another one may still move over, but never the page of before.
        func clears(_ room: Room, unless id: String) { if let front = room.front, all[id]?.host !== front { room.empties() } }

        /// It is all you see at once. The others leave the window when it has been drawn, which takes them a while.
        private func returns(_ host: NSView, in room: Room) {
            noted("kept-returns")
            host.layer?.removeAnimation(forKey: Self.leaves)
            room.stands(host, .above)
            tidies(room)
        }

        /// It takes its place under the one that was there, which fades away over it.
        private func opens(_ host: NSView, under old: NSView?, in room: Room, from: CGFloat) {
            if without("first"), !room.bounds.isEmpty {
                let began = MacTrial.now
                host.frame = room.bounds
                host.layoutSubtreeIfNeeded()
                MacLaunch.says(String(format: "a new page laid out before the window, took %.1f ms", MacTrial.now - began))
            }
            guard let old, Page.covers, !NSWorkspace.shared.accessibilityDisplayShouldReduceMotion else {
                room.stands(host, .above)
                tidies(room)
                return
            }
            room.stands(host, .below)
            CATransaction.begin()
            CATransaction.setCompletionBlock { [weak self] in MainActor.assumeIsolated { self?.tidies(room) } }
            let fade = Self.moves("opacity", from: 1, to: 0)
            fade.fillMode = .forwards
            fade.isRemovedOnCompletion = false
            old.layer?.add(fade, forKey: Self.leaves)
            let comes = Self.moves("position.y", from: from, to: 0)
            comes.isAdditive = true
            host.layer?.add(comes, forKey: nil)
            CATransaction.commit()
        }

        private func tidies(_ room: Room) {
            Task {
                try? await Task.sleep(for: .milliseconds(50))
                room.clears()
                if without("asks") { room.asks() }
                if without("deep") { room.deep() }
                let stay = Set(last.keys)
                all = all.filter { stay.contains($0.key) }
            }
        }

        private static func moves(_ what: String, from: CGFloat, to: CGFloat) -> CASpringAnimation {
            let moves = CASpringAnimation(perceptualDuration: Spring.settle.duration, bounce: 0)
            moves.keyPath = what
            moves.fromValue = from
            moves.toValue = to
            moves.duration = moves.settlingDuration
            return moves
        }
    }

    /// Where the page stands. While another leaves over it, only the one that stays takes the pointer.
    final class Room: NSView {
        private(set) weak var front: NSView?

        override var isFlipped: Bool { true }

        override func hitTest(_ point: NSPoint) -> NSView? {
            if let page = Quiet.now?.page, let front, page.isDescendant(of: front) { return frame.contains(point) ? page : nil }
            return front?.hitTest(convert(point, from: superview))
        }

        /// The page that keeps its tree for whoever reads it.
        private weak var read: NSView?

        override func accessibilityChildren() -> [Any]? {
            MacLaunch.asked("the room")
            if without("plain") { return super.accessibilityChildren() }
            if without("heals") { heals() }
            if !MacTrial.words.isDisjoint(with: ["sizes", "nudge", "moves"]) { finds() }
            return children()
        }

        private func children() -> [Any]? { front.map { NSAccessibility.unignoredChildren(from: [$0]) } }

        override func accessibilityHitTest(_ point: NSPoint) -> Any? {
            MacLaunch.asked("the room at a point")
            if !MacTrial.words.isDisjoint(with: ["sizes", "nudge", "moves"]) { finds() }
            return super.accessibilityHitTest(point)
        }

        private let found = NSHashTable<NSView>.weakObjects()

        /// Trial only: whoever reads a page for the first time finds the rows too that came in before that. The list looks for its
        /// rows anew when the page is another size, or stands elsewhere, for a moment that nobody sees.
        private func finds() {
            guard let front, !found.contains(front), !bounds.isEmpty else { return }
            found.add(front)
            let began = MacTrial.now
            var parts = 0
            if !without("nudge") { Self.reads(front, &parts) }
            if without("moves") {
                FeedStand.steps(in: front)
            } else {
                front.setFrameSize(NSSize(width: bounds.width, height: (bounds.height / 2).rounded()))
                front.layoutSubtreeIfNeeded()
                front.frame = bounds
                front.layoutSubtreeIfNeeded()
            }
            MacLaunch.says(String(format: "found, %d parts, took %.1f ms", parts, MacTrial.now - began))
        }

        /// Trial only: asks for everything on the page, down to the last word, as VoiceOver does it.
        func deep() {
            guard let front else { return }
            let began = MacTrial.now
            var parts = 0
            Self.reads(front, &parts)
            MacLaunch.says(String(format: "asked down to the words at the opening, %d parts, took %.1f ms", parts, MacTrial.now - began))
        }

        private static func reads(_ part: Any, _ parts: inout Int) {
            let asks = NSSelectorFromString("accessibilityChildren")
            parts += 1
            guard let part = part as? NSObject, part.responds(to: asks), let under = part.perform(asks)?.takeUnretainedValue() as? [Any] else { return }
            for one in under { reads(one, &parts) }
        }

        /// Trial only: the page is asked as it opens, and keeps its tree from then on.
        func asks() {
            let began = MacTrial.now
            let found = children()?.count ?? 0
            MacLaunch.says(String(format: "asked at the opening, %d, took %.1f ms", found, MacTrial.now - began))
        }

        /// Trial only: whoever reads a page for the first time makes all of its rows say anew what they are.
        private func heals() {
            guard let front, front !== read else { return }
            read = front
            let began = MacTrial.now
            _ = children()
            FeedStand.reads()
            front.layoutSubtreeIfNeeded()
            MacLaunch.says(String(format: "healed, took %.1f ms", MacTrial.now - began))
        }

        override func setFrameSize(_ size: NSSize) {
            super.setFrameSize(size)
            MacLaunch.says("room \(size)")
            if !without("born") || !bounds.isEmpty { for view in subviews { view.frame = bounds } }
            if without("early"), window == nil, !bounds.isEmpty { lays() }
        }

        /// Trial only: the page is laid out before the window has it.
        private func lays() {
            let began = MacTrial.now
            front?.layoutSubtreeIfNeeded()
            MacLaunch.says(String(format: "laid out before the window, took %.1f ms", MacTrial.now - began))
        }

        /// A new room has no size yet. A page that comes back keeps its own until then, or it would be laid out twice.
        func stands(_ view: NSView, _ place: NSWindow.OrderingMode) {
            if place == .above { for other in subviews { other.alphaValue = 0 } }
            view.alphaValue = 1
            front = view
            if !bounds.isEmpty { view.frame = bounds }
            addSubview(view, positioned: place, relativeTo: nil)
        }

        func clears() { for view in subviews where view !== front { view.removeFromSuperview() } }

        func empties() {
            front = nil
            clears()
        }
    }
#endif
