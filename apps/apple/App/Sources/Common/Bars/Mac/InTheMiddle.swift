#if os(macOS)
    import AppKit
    import DesignSystem
    import SwiftUI

    /// Where the title in the middle of a page can be pressed. An object, like `PaneRoom`.
    @MainActor
    @Observable
    final class PageRoom {
        fileprivate var pressed = false
        fileprivate private(set) var name: CGFloat = 160
        fileprivate private(set) var title: CGFloat = 360
        private var width: CGFloat = 640
        private var lead: CGFloat = 7
        private var rested: Columns?
        @ObservationIgnored fileprivate weak var page: NSView?
        @ObservationIgnored fileprivate weak var bar: NSView?
        @ObservationIgnored private var wide: CGFloat = 640
        @ObservationIgnored private var resting: Task<Void, Never>?

        /// Which columns show. While one comes or goes the toolbar holds the old items and the new, and with one as wide as
        /// half the page they would not fit.
        fileprivate struct Columns: Equatable {
            let side, pane, wide: Bool

            @MainActor
            init(_ nav: Nav) { (side, pane, wide) = (nav.sideShown, nav.paneShown, nav.paneWide) }
        }

        @ObservationIgnored fileprivate var columns: Columns? { didSet { if columns != oldValue { looksAgain() } } }

        fileprivate func middle(_ columns: Columns) -> CGFloat { rested == columns ? width / 2 - lead : 0 }

        fileprivate func names(_ wide: CGFloat) { if name != wide { name = wide } }

        /// AppKit lays out the whole toolbar for an item of another width. So the item follows its page once that rests, and
        /// at once only where the other items need the room.
        fileprivate func takes(_ wide: CGFloat) {
            self.wide = wide
            let room = min(360, max(60, wide - 2 * max(60, lead + BarLine.gap)))
            if title != room { title = room }
            if wide < width, !Edges.shared.moves { width = wide }
            looksAgain()
        }

        fileprivate func looksAgain() {
            resting?.cancel()
            resting = Task { [weak self] in
                try? await Task.sleep(for: .milliseconds(350))
                guard !Task.isCancelled, let self, !Edges.shared.moves else { return }
                if width != wide { width = wide }
                if rested != columns { rested = columns }
                guard let page, let bar, page.window != nil, page.window === bar.window else { return }
                let now = bar.convert(NSPoint.zero, to: nil).x - page.convert(NSPoint.zero, to: nil).x
                if now >= 0, now < width / 2, abs(now - lead) > 0.25 { lead = now }
            }
        }
    }

    extension EnvironmentValues {
        @Entry var pageRoom: PageRoom?
    }

    /// Draws a title in the middle of its page. The page has it, so it goes along with the page in every movement. The toolbar
    /// lies over it and keeps every press, so `PressesTitle` stands there in its place.
    struct InTheMiddle<Title: View>: ViewModifier {
        @Environment(\.pageRoom) private var room
        let on: Bool
        let title: Title

        func body(content: Content) -> some View {
            content.overlay(alignment: .top) {
                if on, let room {
                    title
                        .environment(\.titleRoom, room.title)
                        .onGeometryChange(for: CGFloat.self) {
                            $0.size.width
                        } action: {
                            room.names($0)
                        }
                        .scaleEffect(room.pressed ? 0.98 : 1)
                        .animation(.snap, value: room.pressed)
                        .frame(height: 2 * OnTheLine.middle)
                        .frame(maxWidth: .infinity)
                        .allowsHitTesting(false)
                        .accessibilityHidden(true)
                        .ignoresSafeArea(edges: .top)
                }
            }
        }
    }

    /// The toolbar begins an item where it likes, so this one reaches from there to the title's end.
    struct PressesTitle: View {
        @Environment(\.pageRoom) private var room
        @Environment(Nav.self) private var nav
        let title: BarName
        let action: () -> Void

        var body: some View {
            Middle(at: room?.middle(PageRoom.Columns(nav)) ?? 0) {
                Button(action: action) { Color.clear.frame(width: room?.name ?? 0, height: 40).contentShape(Capsule()) }
                    .buttonStyle(Tells(room: room))
                    .accessibilityLabel(title.said)
                    .accessibilityValue(title.tells)
                    .accessibilityIdentifier(title.id)
                    .modifier(OpensSettings(project: title.project))
            }
            .background(alignment: .leading) { Stands { room?.bar = $0 }.frame(width: 0, height: 0) }
            .onAppear { room?.looksAgain() }
        }
    }

    private struct Tells: ButtonStyle {
        let room: PageRoom?

        func makeBody(configuration: Configuration) -> some View {
            configuration.label.onChange(of: configuration.isPressed) { _, down in room?.pressed = down }
        }
    }

    struct TellsItsRoom: ViewModifier {
        @Environment(Nav.self) private var nav
        @State private var room = PageRoom()

        func body(content: Content) -> some View {
            content
                .environment(\.pageRoom, room)
                .background(alignment: .leading) { Stands { room.page = $0 }.frame(width: 0, height: 0) }
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.width
                } action: {
                    room.takes($0)
                }
                .onChange(of: PageRoom.Columns(nav), initial: true) { _, now in room.columns = now }
                .onChange(of: Edges.shared.moves) { _, _ in room.looksAgain() }
        }
    }

    private struct Stands: NSViewRepresentable {
        let says: (NSView) -> Void

        func makeNSView(context: Context) -> NSView {
            let view = NSView()
            says(view)
            return view
        }

        func updateNSView(_ view: NSView, context: Context) { says(view) }
    }

    private struct Middle: Layout {
        let at: CGFloat

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
            guard let own = subviews.first?.sizeThatFits(.unspecified) else { return .zero }
            return CGSize(width: max(own.width, at + own.width / 2), height: own.height)
        }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
            guard let title = subviews.first else { return }
            let own = title.sizeThatFits(.unspecified)
            title.place(at: CGPoint(x: bounds.minX + max(0, at - own.width / 2), y: bounds.midY - own.height / 2), proposal: ProposedViewSize(own))
        }
    }
#endif
