import AppRules
import DesignSystem
import SwiftUI

extension EnvironmentValues {
    /// How far below the window's top edge an iPad's glass stands. A Mac's stands in the middle of its bar.
    @Entry var deskTop: CGFloat = Kit.pointer ? 0 : 8
}

struct DeskBar<Title: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(\.deskTop) private var top
    @Environment(\.deskTab) private var tab
    @Environment(Nav.self) private var nav
    @State private var held = Held<BarRoom>()
    var name = ""
    var back: (() -> Void)?
    let hasButtons: Bool
    var beside: [AnyView] = []
    var choice: AnyView?
    var aside: CGFloat = 0
    let title: Title
    let buttons: Buttons

    func body(content: Content) -> some View {
        #if os(macOS)
            content.modifier(BarWords(name: name)).overlay(alignment: .top) {
                row.frame(height: BarLine.high)
                    .background { MovesTheWindow() }
                    .ignoresSafeArea(edges: .top)
            }
        #else
            content
                .safeAreaInset(edge: .top, spacing: 0) {
                    row.id(covered).transition(.identity).padding(.top, top)
                        .frame(height: top + BarLine.high, alignment: .top)
                        .background { Color.clear.contentShape(Rectangle()).onTapGesture {}.accessibilityHidden(true) }
                }
        #endif
    }

    private var row: some View {
        Group {
            if place == .page {
                main
            } else {
                PaneRow(back: back, hasButtons: hasButtons, aside: aside, title: title, beside: beside, buttons: buttons)
            }
        }
        .menuStyle(.button)
        .buttonStyle(BarIcon())
        .frame(height: BarLine.side)
    }

    /// The buttons of the projects and of the pane stand by themselves (`DeskTools`, `StandingSide`, `StandingToggle`).
    private var main: some View {
        let ends = held(BarRoom(start: start, end: end), while: tab == nil || tab == nav.tab)
        return BarPlaces(ends: ends) {
            HStack(spacing: BarLine.gap) { if host == .cover { CloseButton() } }
            title.environment(\.titleRoom, 360)
            HStack(spacing: BarLine.gap) {
                choice
                ForEach(beside.indices, id: \.self) { beside[$0] }
                if hasButtons { buttons }
            }
        }
        .containerCornerOffset(host == .cover ? .leading : [], sizeToFit: true)
    }

    /// Without a list beside it a page of a Mac has the window's own buttons at its head, and where the projects are only hidden
    /// their button, on an iPad too.
    private var start: CGFloat {
        if host == .window { return 95 }
        let away = host == .column && nav.sideFolds && !nav.sideBeside
        guard Kit.pointer, !nav.sideBeside else { return BarLine.inset + (away ? BarLine.side + BarLine.gap : 0) }
        return away ? 86 : 43
    }

    private var end: CGFloat { BarLine.inset + (host == .column && nav.hasPane && !nav.paneShown ? BarLine.side + BarLine.gap : 0) }
}

private struct BarRoom {
    let start: CGFloat
    let end: CGFloat
}

/// What stands in the bar of a page: a button that closes it, the title in the middle and the page's own buttons. The title
/// moves aside only for buttons it would touch.
private struct BarPlaces: Layout {
    let ends: BarRoom

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize { proposal.replacingUnspecifiedDimensions() }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard subviews.count == 3 else { return }
        let (close, title, tail) = (subviews[0], subviews[1], subviews[2])
        let (before, behind) = (close.sizeThatFits(.unspecified).width, tail.sizeThatFits(.unspecified).width)
        let (start, end) = (ends.start, ends.end)
        let from = start + (before > 0 ? before + BarLine.gap : 0)
        let most = bounds.width - end - (behind > 0 ? behind + BarLine.gap : 0)
        let wide = title.sizeThatFits(ProposedViewSize(width: max(0, most - from), height: bounds.height)).width
        let x = min(max((bounds.width - wide) / 2, from), max(from, most - wide))
        place(close, at: start, wide: before, in: bounds)
        place(title, at: x, wide: wide, in: bounds)
        place(tail, at: bounds.width - end - behind, wide: behind, in: bounds)
    }

    private func place(_ view: LayoutSubview, at x: CGFloat, wide: CGFloat, in bounds: CGRect) {
        view.place(at: CGPoint(x: bounds.minX + x, y: bounds.midY), anchor: .leading, proposal: ProposedViewSize(width: wide, height: bounds.height))
    }
}
