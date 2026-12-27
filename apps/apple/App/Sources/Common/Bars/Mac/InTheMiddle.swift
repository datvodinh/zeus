#if os(macOS)
    import AppKit
    import DesignSystem
    import SwiftUI

    /// How wide the page beside the sidebar is, and where in it the toolbar begins its title. An object, like `PaneRoom`.
    @MainActor
    @Observable
    final class PageRoom {
        private(set) var width: CGFloat = 640
        /// The width it had when an edge began to move: until that is over the toolbar's item keeps its size.
        var stood: CGFloat?
        private var looks = 0
        @ObservationIgnored fileprivate weak var page: NSView?
        @ObservationIgnored fileprivate weak var bar: NSView?
        @ObservationIgnored private var begins: CGFloat = 7
        @ObservationIgnored private var resting: Task<Void, Never>?
        @ObservationIgnored private var turned = Date.distantPast

        var middle: CGFloat { width / 2 - lead }
        var item: CGFloat { (stood ?? width) / 2 - lead }
        var title: CGFloat { min(360, max(60, (stood ?? width) - 120)) }
        /// The pane comes or goes, and the title travels with the page's middle. At an edge it goes along at once.
        var travels: Bool { Date().timeIntervalSince(turned) < 0.5 }

        func takes(_ wide: CGFloat) {
            if width != wide { width = wide }
            looksAgain()
        }

        func turns() { turned = Date() }

        /// The toolbar places its items after the page has its width, so where the title begins is read once more at rest.
        func looksAgain() {
            resting?.cancel()
            resting = Task { [weak self] in
                try? await Task.sleep(for: .milliseconds(200))
                guard !Task.isCancelled, let self else { return }
                let was = begins
                if abs(lead - was) > 0.25 { looks += 1 }
            }
        }

        private var lead: CGFloat {
            _ = looks
            guard !Edges.shared.moves, let page, let bar, page.window != nil, page.window === bar.window else { return begins }
            let now = bar.convert(NSPoint.zero, to: nil).x - page.convert(NSPoint.zero, to: nil).x
            if now >= 0, now < width / 2 { begins = now }
            return begins
        }
    }

    extension EnvironmentValues {
        @Entry var pageRoom: PageRoom?
    }

    /// A title in the middle of its page. The toolbar begins an item where it likes and gives no press to what lies beside
    /// it, so the item reaches from there to the title's end.
    struct InTheMiddle<Title: View>: View {
        let room: PageRoom?
        let title: Title

        var body: some View {
            let middle = room?.middle ?? 0
            Middle(at: middle, item: room?.item ?? 0) { title.environment(\.titleRoom, room?.title ?? 240) }
                .transaction(value: middle) {
                    guard room?.travels == true else { return }
                    $0.disablesAnimations = false
                    $0.animation = .travel
                }
                .background(alignment: .leading) { Stands { room?.bar = $0 }.frame(width: 0, height: 0) }
                .onAppear { room?.looksAgain() }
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
                .onChange(of: nav.paneShown) { _, _ in room.turns() }
                .onChange(of: nav.paneWide) { _, _ in room.turns() }
                .onChange(of: nav.sideShown) { _, _ in room.looksAgain() }
                .onChange(of: Edges.shared.moves) { _, moves in room.stood = moves ? room.width : nil }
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
        let item: CGFloat

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
            guard let own = subviews.first?.sizeThatFits(.unspecified) else { return .zero }
            return CGSize(width: max(own.width, item + own.width / 2), height: own.height)
        }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
            guard let title = subviews.first else { return }
            let own = title.sizeThatFits(.unspecified)
            title.place(at: CGPoint(x: bounds.minX + max(0, at - own.width / 2), y: bounds.midY - own.height / 2), proposal: ProposedViewSize(own))
        }
    }
#endif
