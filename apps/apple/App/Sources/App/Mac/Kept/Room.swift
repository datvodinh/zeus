#if os(macOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    /// How wide the page in a room is, told to the page itself: nothing is handed down to it from the window (`Around`).
    @MainActor
    @Observable
    final class Lane {
        private(set) var room: PageRoom?

        fileprivate func stands(_ stand: PageStand) {
            let now = PageRoom(wide: stand.wide, ahead: stand.ahead, under: stand.under, lines: stand.lines.wide)
            if now != room { room = now }
        }
    }

    struct InLane: ViewModifier {
        let lane: Lane?

        func body(content: Content) -> some View {
            let room = lane?.room
            content.padding(.leading, room?.ahead ?? 0).padding(.trailing, room?.under ?? 0).inRoom(room)
        }
    }

    /// Where the page stands. While another leaves over it, only the one that stays takes the pointer.
    final class Room: NSView {
        private static var rooms = 0
        /// The later a room was made, the higher.
        let number: Int
        var covered = false
        /// Shows the page that a newer room still has.
        var asks: (@MainActor () -> Void)?
        /// What to do once a page has left this room.
        var left: (@MainActor () -> Void)?
        private(set) weak var front: NSView?
        private weak var lane: Lane?
        private var stand: PageStand
        private var beside: DeskBeside?
        private var resting: Task<Void, Never>?

        init(widest: CGFloat) {
            stand = PageStand(widest: Double(widest))
            Self.rooms += 1
            number = Self.rooms
            super.init(frame: .zero)
        }

        required init?(coder: NSCoder) { nil }

        override var isFlipped: Bool { true }

        override func hitTest(_ point: NSPoint) -> NSView? {
            let (at, shown) = (convert(point, from: superview), shown)
            guard bounds.contains(at), Double(at.x) >= shown.ahead, Double(at.x) <= shown.ahead + shown.wide else { return nil }
            if let page = Quiet.now?.page, let front, page.isDescendant(of: front) { return page }
            return front?.hitTest(at)
        }

        override func accessibilityChildren() -> [Any]? { front.map { NSAccessibility.unignoredChildren(from: [$0]) } }

        /// The window says a size again in each pass of a layout. A page laid out anew for that asks for another pass, without end,
        /// and AppKit ends the app.
        override func setFrameSize(_ size: NSSize) {
            guard size != frame.size else { return }
            let (was, first) = (bounds.width, bounds.isEmpty)
            super.setFrameSize(size)
            if bounds.width != was {
                if stand.wide == 0 { stands() } else { steps() }
                waits()
            }
            lays()
            if first { settles() }
        }

        override func viewDidMoveToWindow() {
            super.viewDidMoveToWindow()
            if window != nil { settles() }
        }

        /// A page gets its room while the window lays itself out, and what it asks for then can be lost: it would stand empty until
        /// the window changes its size. So it is laid out once more when that is over.
        private func settles() {
            Task { [weak self] in
                guard let self, window != nil, !bounds.isEmpty, let page = front, page.superview === self else { return }
                page.needsLayout = true
                page.layoutSubtreeIfNeeded()
            }
        }

        /// The list or the pane comes or goes, and the page has its new room at once: what is in it goes there in one movement.
        /// An edge that you drag takes the page along a step at a time.
        func goes(beside now: DeskBeside?) {
            let was = shown
            beside = now
            guard front != nil, !bounds.isEmpty, was != shown else { return }
            if Edges.shared.moves {
                steps()
                lays()
            } else {
                stands()
                withAnimation(.travel.inStep) { lays() }
            }
            waits()
        }

        /// How much of the page shows between the list and the pane, which lie over the rest.
        private var shown: (ahead: Double, wide: Double) {
            let room = Double(bounds.width)
            guard let beside else { return (0, room) }
            let places = DeskColumns.mac.places(in: room + DeskColumns.mac.strip, beside)
            return (places.ahead, places.page)
        }

        private func steps() { stand.steps(to: shown.wide, ahead: shown.ahead, of: Double(bounds.width)) }

        private func stands() { stand.stands(in: shown.wide, ahead: shown.ahead, of: Double(bounds.width)) }

        /// A page is laid out for a width of its own only when that changes. One with room beside its middle just moves.
        private func lays() {
            let scale = window?.backingScaleFactor ?? 2
            let place = NSRect(x: (stand.x * scale).rounded() / scale, y: 0, width: stand.all, height: bounds.height)
            clipsToBounds = stand.x != 0
            for page in subviews { page.frame = place }
            // A page that went on to another room has the width of that one.
            guard front?.superview === self else { return }
            lane?.stands(stand)
            front?.needsLayout = true
        }

        private func waits() {
            resting?.cancel()
            resting = Task { [weak self] in
                try? await Task.sleep(for: .milliseconds(150))
                if !Task.isCancelled { self?.rests() }
            }
        }

        private func rests() {
            guard !bounds.isEmpty else { return }
            let was = stand
            stands()
            if stand != was { lays() }
        }

        /// A new room has no size yet. A page that comes back keeps its own until then, or it would be laid out twice.
        func stands(_ view: NSView, _ lane: Lane, _ place: NSWindow.OrderingMode) {
            if place == .above { for other in subviews { other.alphaValue = 0 } }
            view.alphaValue = 1
            (front, self.lane) = (view, lane)
            addSubview(view, positioned: place, relativeTo: nil)
            if !bounds.isEmpty { lays() }
            settles()
        }

        func clears() {
            for view in subviews where view !== front { view.removeFromSuperview() }
            guard let left else { return }
            self.left = nil
            Task { left() }
        }

        func empties() {
            (front, lane, asks) = (nil, nil, nil)
            clears()
        }
    }
#endif
