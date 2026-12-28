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
            let now = PageRoom(wide: stand.wide, under: stand.under, lines: stand.lines.wide)
            if now != room { room = now }
        }
    }

    struct InLane: ViewModifier {
        let lane: Lane?

        func body(content: Content) -> some View {
            let room = lane?.room
            content.padding(.trailing, room?.under ?? 0).inRoom(room)
        }
    }

    /// What stands beside a page.
    struct Neighbors: Equatable {
        let side: Bool
        let pane: Bool
        let wide: Bool

        /// What the sidebar leaves of a window for the page and the pane.
        fileprivate func room(in window: Double) -> Double {
            let cols = DeskColumns.mac
            return window - (side ? cols.sidebar(dragged: Self.kept("sideWidth") ?? cols.sidebar) : 0)
        }

        /// What the pane leaves of that for the page, the same as they are laid out for (`Beside`).
        fileprivate func page(in room: Double) -> Double {
            guard pane else { return room }
            let cols = DeskColumns.mac
            let dragged = wide ? Self.kept("paneWideWidth") ?? cols.paneWide : Self.kept("paneWidth") ?? cols.pane
            return room - cols.pane(dragged: dragged, most: cols.paneMax(room: room, sidebar: side))
        }

        private static func kept(_ key: String) -> Double? { UserDefaults.standard.object(forKey: key) as? Double }
    }

    /// Where the page stands. While another leaves over it, only the one that stays takes the pointer.
    final class Room: NSView {
        private static var rooms = 0
        /// The later a room was made, the higher.
        let number: Int
        var covered = false
        private(set) weak var front: NSView?
        private weak var lane: Lane?
        private let goesUnder: Bool
        private var stand: PageStand
        private var beside: Neighbors?
        /// How wide the page will be when what moves beside it stands, and when it does at the latest.
        private var way: (to: Double, until: Date)?
        /// The pane comes or goes, and the page has its new width already.
        private var turns = false
        private var resting: Task<Void, Never>?

        init(widest: CGFloat, goesUnder: Bool) {
            self.goesUnder = goesUnder
            stand = PageStand(widest: Double(widest))
            Self.rooms += 1
            number = Self.rooms
            super.init(frame: .zero)
        }

        required init?(coder: NSCoder) { nil }

        override var isFlipped: Bool { true }

        override func hitTest(_ point: NSPoint) -> NSView? {
            if let page = Quiet.now?.page, let front, page.isDescendant(of: front) { return frame.contains(point) ? page : nil }
            return frame.contains(point) ? front?.hitTest(convert(point, from: superview)) : nil
        }

        override func accessibilityChildren() -> [Any]? { front.map { NSAccessibility.unignoredChildren(from: [$0]) } }

        override func setFrameSize(_ size: NSSize) {
            let was = bounds.width
            super.setFrameSize(size)
            if bounds.width != was {
                if Edges.shared.moves { (turns, way) = (false, nil) }
                if stand.wide == 0 { stand.stands(in: wide, of: all) } else if !turns { stand.steps(to: wide, of: all) }
                waits()
            }
            lays()
        }

        /// The pane or the sidebar comes or goes. A page that goes on under the pane has its new width at once then, and what is
        /// in it goes there in one movement. The sidebar moves a step at a time, and only the lines hear where that ends.
        func goes(beside now: Neighbors) {
            let was = beside
            beside = now
            guard goesUnder, let was, was != now, front != nil, !bounds.isEmpty, let window = window?.contentView?.bounds.width else { return }
            turns = was.side == now.side
            let goal = now.page(in: turns ? all : now.room(in: Double(window)))
            way = (goal, Date().addingTimeInterval(1))
            FeedProbe.shared.note("aims at \(goal) sidebar \(now.side) pane \(now.pane) in a window of \(window)")
            if turns {
                stand.stands(in: goal, of: all)
                withAnimation(.travel.inStep) { lays() }
            } else {
                stand.knows(goal)
                lays()
            }
            waits()
        }

        private var wide: Double { Double(bounds.width) }

        /// As far as the window goes. The pane lies over the page there.
        private var all: Double {
            guard goesUnder, let window = window?.contentView?.bounds.width else { return wide }
            return max(wide, Double(window - convert(NSPoint.zero, to: nil).x))
        }

        /// A page is laid out for a width of its own only when that changes. One with room beside its middle just moves.
        private func lays() {
            let scale = window?.backingScaleFactor ?? 2
            let place = NSRect(x: (stand.x * scale).rounded() / scale, y: 0, width: stand.all, height: bounds.height)
            clipsToBounds = stand.x != 0
            for page in subviews { page.frame = place }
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
            if let way, abs(way.to - wide) > 1, way.until > Date() {
                waits()
                return
            }
            (turns, way) = (false, nil)
            guard !bounds.isEmpty else { return }
            stand.stands(in: wide, of: all)
            lays()
        }

        /// A new room has no size yet. A page that comes back keeps its own until then, or it would be laid out twice.
        func stands(_ view: NSView, _ lane: Lane, _ place: NSWindow.OrderingMode) {
            if place == .above { for other in subviews { other.alphaValue = 0 } }
            view.alphaValue = 1
            (front, self.lane) = (view, lane)
            addSubview(view, positioned: place, relativeTo: nil)
            if !bounds.isEmpty { lays() }
        }

        func clears() { for view in subviews where view !== front { view.removeFromSuperview() } }

        func empties() {
            (front, lane) = (nil, nil)
            clears()
        }
    }
#endif
