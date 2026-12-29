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
        /// Whether it goes on under the list and the pane, from the strip of icons to the window's edge.
        static var goesUnder: Bool { get }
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
            let lane = Lane()
            /// A page says Today and Yesterday, so one from another day is made anew.
            let day: Date

            init(_ page: Page, on day: Date) {
                var page = page
                page.around.lane = lane
                self.page = page
                self.day = day
                host = NSHostingView(rootView: page)
                host.sizingOptions = []
                host.safeAreaRegions = []
            }

            func takes(_ next: Page) {
                page = next
                page.around.lane = lane
                host.rootView = page
            }
        }

        private var last = LastPages<String>()
        private var all: [String: One] = [:]

        func shows(_ next: Page, in room: Room) {
            room.asks = nil
            if let other = newer(than: room, with: next.id) {
                room.asks = { [weak self, weak room] in
                    guard let self, let room, room.window != nil, !room.covered else { return }
                    self.shows(next, in: room)
                }
                other.left = { [weak room] in room?.asks?() }
                Task { if newer(than: room, with: next.id) == nil { room.asks?() } }
                return
            }
            let (old, today) = (room.front, Calendar.current.startOfDay(for: Date()))
            last.forgets { all[$0]?.page.around.client !== next.around.client || all[$0]?.day != today }
            last.goes(to: next.id)
            guard let one = all[next.id], one.page.around.client === next.around.client, one.day == today || one.host === old else {
                let new = One(next, on: today)
                all[next.id] = new
                opens(new, under: old, in: room)
                return
            }
            if one.host !== old || one.host.superview !== room {
                one.takes(next)
                returns(one, in: room)
            } else if !next.around.looks(like: one.page.around) {
                var next = next
                next.around.since = one.page.around.since
                one.takes(next)
            }
        }

        /// The newer room that shows the page, if it is not on its way out. The window makes its columns twice as the app starts,
        /// and the first of them still ask for their page then.
        private func newer(than room: Room, with id: String) -> Room? {
            guard let other = all[id]?.host.superview as? Room, other.number > room.number, !other.covered else { return nil }
            return other
        }

        /// A covered room goes on showing its page, which another one may still move over, but never the page of before.
        func clears(_ room: Room, unless id: String) {
            room.asks = nil
            if let front = room.front, all[id]?.host !== front { room.empties() }
        }

        /// It is all you see at once. The others leave the window when it has been drawn, which takes them a while.
        private func returns(_ one: One, in room: Room) {
            one.host.layer?.removeAnimation(forKey: Self.leaves)
            room.stands(one.host, one.lane, .above)
            tidies(room)
        }

        /// It takes its place under the one that was there, which fades away over it.
        private func opens(_ one: One, under old: NSView?, in room: Room) {
            guard let old, Page.covers, !NSWorkspace.shared.accessibilityDisplayShouldReduceMotion else {
                room.stands(one.host, one.lane, .above)
                tidies(room)
                return
            }
            room.stands(one.host, one.lane, .below)
            CATransaction.begin()
            CATransaction.setCompletionBlock { [weak self] in MainActor.assumeIsolated { self?.tidies(room) } }
            old.layer?.add(Self.fade, forKey: Self.leaves)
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

        private static var fade: CASpringAnimation {
            let fade = CASpringAnimation(perceptualDuration: Spring.settle.duration, bounce: 0)
            fade.keyPath = "opacity"
            fade.fromValue = 1
            fade.toValue = 0
            fade.duration = fade.settlingDuration
            fade.fillMode = .forwards
            fade.isRemovedOnCompletion = false
            return fade
        }
    }
#endif
