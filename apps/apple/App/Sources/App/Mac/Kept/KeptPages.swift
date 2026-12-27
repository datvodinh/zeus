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
            guard !stands(next.id, after: room) else {
                Task { if room.window != nil, !room.covered, !stands(next.id, after: room) { shows(next, in: room, from: from) } }
                return
            }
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

        /// Whether a newer room shows the page, one that is not on its way out. The window makes its columns twice as the app
        /// starts, and the first of them still ask for their page then.
        private func stands(_ id: String, after room: Room) -> Bool {
            guard let other = all[id]?.host.superview as? Room else { return false }
            return other.number > room.number && !other.covered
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
        private static var rooms = 0
        /// The later a room was made, the higher.
        let number: Int
        var covered = false
        private(set) weak var front: NSView?
        private let widest: CGFloat
        private var resting: Task<Void, Never>?

        init(widest: CGFloat) {
            self.widest = widest
            Self.rooms += 1
            number = Self.rooms
            super.init(frame: .zero)
        }

        required init?(coder: NSCoder) { nil }

        override var isFlipped: Bool { true }

        override func hitTest(_ point: NSPoint) -> NSView? {
            if let page = Quiet.now?.page, let front, page.isDescendant(of: front) { return frame.contains(point) ? page : nil }
            return front?.hitTest(convert(point, from: superview))
        }

        override func accessibilityChildren() -> [Any]? { front.map { NSAccessibility.unignoredChildren(from: [$0]) } }

        override func setFrameSize(_ size: NSSize) {
            super.setFrameSize(size)
            for view in subviews { view.frame = place(of: view) }
            logged("W", String(format: "%.2f wide, page %.2f", size.width, front?.frame.width ?? 0))
        }

        /// A page that only moves while the room gets wider or narrower is laid out once, when that is over.
        private func place(of page: NSView) -> NSRect {
            let wide = page.frame.width
            guard PageMoves.only(page: Double(wide), room: Double(bounds.width), widest: Double(widest)) else { return bounds }
            clipsToBounds = true
            resting?.cancel()
            resting = Task { [weak self] in
                try? await Task.sleep(for: .milliseconds(150))
                if !Task.isCancelled { self?.rests() }
            }
            let scale = window?.backingScaleFactor ?? 2
            return NSRect(x: ((bounds.width - wide) / 2 * scale).rounded() / scale, y: 0, width: wide, height: bounds.height)
        }

        private func rests() {
            clipsToBounds = false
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
