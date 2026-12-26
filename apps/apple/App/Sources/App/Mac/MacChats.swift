#if os(macOS)
    import AppRules
    import ClientKit
    import DesignSystem
    import QuartzCore
    import SwiftUI

    /// The chat you are in, in a view of its own. Those you were in before stay as they were (`KeptChats`), so going back
    /// to one builds nothing.
    struct MacChats: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        @Environment(\.online) private var online
        @Environment(\.connecting) private var connecting
        let project: String
        let kept: KeptChats
        /// How high the window's bar is. The chat goes on under it.
        let top: CGFloat
        /// How far below its place a chat starts that was not open yet.
        let from: CGFloat

        var body: some View {
            let _ = noted("chats")
            ChatRoom(
                chat: MacChat(project: project, top: top, online: online, connecting: connecting, model: model, client: client, nav: nav),
                kept: kept, from: from
            )
            .padding(.top, -top)
        }
    }

    /// The root of a chat's own tree. Out of the window nothing is handed down to it, so what a chat needs is said here.
    struct MacChat: View {
        let project: String
        let top: CGFloat
        let online: Bool
        let connecting: Bool
        let model: AppModel
        let client: Client
        let nav: Nav
        var since = Date()

        var body: some View {
            let _ = noted("chat-root")
            ChatPage(project: project)
                .id(MacTrial.shared.round)
                .modifier(TrialShade())
                .steady()
                .safeAreaPadding(.top, top)
                .modifier(ComesAsOne(since: since))
                .environment(\.online, online)
                .environment(\.connecting, connecting)
                .environment(model)
                .environment(client)
                .environment(nav)
                .modifier(AppStyle())
        }

        func looks(like other: Self) -> Bool { top == other.top && online == other.online && connecting == other.connecting }
    }

    private struct TrialShade: ViewModifier {
        func body(content: Content) -> some View { if without("shade") { content.scrollEdgeEffectHidden(true, for: .all) } else { content.modifier(TopFade()) } }
    }

    private struct ChatRoom: NSViewRepresentable {
        let chat: MacChat
        let kept: KeptChats
        let from: CGFloat

        func makeNSView(context: Context) -> Room { Room() }

        func updateNSView(_ room: Room, context: Context) { kept.shows(chat, in: room, from: from) }

        func sizeThatFits(_ proposal: ProposedViewSize, nsView: Room, context: Context) -> CGSize? { proposal.replacingUnspecifiedDimensions() }

        static func dismantleNSView(_ room: Room, coordinator: ()) { room.empties() }
    }

    /// Where the chat stands. While another leaves over it, only the one that stays takes the pointer.
    final class Room: NSView {
        private(set) weak var front: NSView?

        override var isFlipped: Bool { true }

        override func hitTest(_ point: NSPoint) -> NSView? {
            if let page = Quiet.now?.page, let front, page.isDescendant(of: front) { return frame.contains(point) ? page : nil }
            return front?.hitTest(convert(point, from: superview))
        }

        override func accessibilityChildren() -> [Any]? { front.map { NSAccessibility.unignoredChildren(from: [$0]) } }

        func stands(_ view: NSView, _ place: NSWindow.OrderingMode) {
            front = view
            view.frame = bounds
            view.autoresizingMask = [.width, .height]
            addSubview(view, positioned: place, relativeTo: nil)
        }

        func clears() { for view in subviews where view !== front { view.removeFromSuperview() } }

        func empties() { for view in subviews { view.removeFromSuperview() } }
    }

    /// The chats you were in last, each in a view of its own. Only the one you are in is in the window. The others keep all
    /// they drew and take no work, and a chat you go back to is there in the next picture.
    @MainActor
    final class KeptChats {
        private static let leaves = "leaves"

        @MainActor
        private final class One {
            private(set) var chat: MacChat
            let host: NSHostingView<MacChat>
            /// A chat says Today and Yesterday, so one from another day is made anew.
            let day: Date

            init(_ chat: MacChat, on day: Date) {
                self.chat = chat
                self.day = day
                host = NSHostingView(rootView: chat)
                host.sizingOptions = []
                host.safeAreaRegions = []
            }

            func takes(_ next: MacChat) {
                chat = next
                host.rootView = next
            }
        }

        private var last = LastPages<String>()
        private var all: [String: One] = [:]

        func shows(_ next: MacChat, in room: Room, from: CGFloat) {
            noted("chats-shows")
            let (old, today) = (room.front, Calendar.current.startOfDay(for: Date()))
            last.forgets { all[$0]?.chat.client !== next.client || all[$0]?.day != today }
            last.goes(to: next.project)
            guard let one = all[next.project], one.chat.client === next.client, one.day == today || one.host === old else {
                let new = One(next, on: today)
                all[next.project] = new
                opens(new.host, under: old, in: room, from: from)
                return
            }
            if one.host !== old {
                one.takes(next)
                returns(one.host, in: room)
            } else if !next.looks(like: one.chat) {
                var next = next
                next.since = one.chat.since
                one.takes(next)
            }
        }

        /// It lies over the others at once. They leave the window when it has been drawn.
        private func returns(_ host: NSView, in room: Room) {
            noted("chats-returns")
            host.layer?.removeAnimation(forKey: Self.leaves)
            room.stands(host, .above)
            tidies(room)
        }

        /// It takes its place under the one that was there, which fades away over it.
        private func opens(_ host: NSView, under old: NSView?, in room: Room, from: CGFloat) {
            guard let old, !NSWorkspace.shared.accessibilityDisplayShouldReduceMotion else {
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
#endif
