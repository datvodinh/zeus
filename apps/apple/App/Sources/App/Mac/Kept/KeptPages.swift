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
        /// No more of its width than this has anything on it, in the middle.
        static var widest: CGFloat { get }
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
                host = PageHost(rootView: page)
                MacReads.listens(to: host, as: Page.covers ? "chat" : "thread")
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
            (room.widest, room.isPane) = (Page.widest, !Page.covers)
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
        var widest = CGFloat.infinity
        var isPane = false
        private var resting: Task<Void, Never>?
        /// How many steps an edge has made, and whether the page waits for the next one.
        private var steps = 0
        private var waits: Bool { !without("both") && steps > 0 && steps.isMultiple(of: 2) == isPane }

        override var isFlipped: Bool { true }

        override func hitTest(_ point: NSPoint) -> NSView? {
            if let page = Quiet.now?.page, let front, page.isDescendant(of: front) { return frame.contains(point) ? page : nil }
            return front?.hitTest(convert(point, from: superview))
        }

        override func accessibilityChildren() -> [Any]? {
            MacLaunch.asked("the room")
            return front.map { NSAccessibility.unignoredChildren(from: [$0]) }
        }

        override func accessibilityHitTest(_ point: NSPoint) -> Any? {
            MacLaunch.asked("the room at a point")
            return super.accessibilityHitTest(point)
        }

        override func setFrameSize(_ size: NSSize) {
            if size.width != frame.width { steps = Edges.shared.moves && isFast ? steps + 1 : 0 }
            super.setFrameSize(size)
            MacLaunch.says("\(widest < .infinity ? "chat" : "thread") room \(size)")
            for view in subviews { view.frame = place(of: view) }
            if without("early"), window == nil, !bounds.isEmpty {
                let began = MacTrial.now
                front?.layoutSubtreeIfNeeded()
                MacLaunch.says(String(format: "laid out before the window, took %.1f ms", MacTrial.now - began))
            }
        }

        /// Faster than the eye tells a step of the words from one of the edge.
        private var isFast: Bool { !ProcessInfo.processInfo.isLowPowerModeEnabled && (window?.screen?.maximumFramesPerSecond ?? 60) > 75 }

        /// While the room gets wider or narrower, a page that is wide enough only moves. Any other is laid out at every other
        /// step of an edge, the chat and the thread in turns. All of them are laid out once more when that is over.
        private func place(of page: NSView) -> NSRect {
            let wide = page.frame.width
            let moves = min(wide, bounds.width) >= widest && !without("thaws")
            guard wide > 0, wide != bounds.width, moves || waits && max(wide, bounds.width) < widest else { return bounds }
            clipsToBounds = true
            resting?.cancel()
            resting = Task { [weak self] in
                try? await Task.sleep(for: .milliseconds(150))
                if !Task.isCancelled { self?.rests() }
            }
            let scale = window?.backingScaleFactor ?? 2
            let left = bounds.width - wide
            let x = moves ? (left / 2 * scale).rounded() / scale : isPane || Edges.shared.column == .leading ? left : 0
            return NSRect(x: x, y: 0, width: wide, height: bounds.height)
        }

        private func rests() {
            clipsToBounds = false
            steps = 0
            for page in subviews { page.frame = bounds }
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
