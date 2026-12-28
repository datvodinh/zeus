import AppRules
import DesignSystem
import SwiftUI

extension EnvironmentValues {
    /// How far below the window's top edge an iPad's glass stands.
    @Entry var deskTop: CGFloat = 8
}

struct DeskBar<Title: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(\.deskTop) private var top
    @Environment(\.ground) private var ground
    @Environment(Nav.self) private var nav
    var name = ""
    var back: (() -> Void)?
    let hasButtons: Bool
    var beside: [AnyView] = []
    var choice: AnyView?
    var feeds = false
    var aside: CGFloat = 0
    /// How far its first words stand in from the title's own edge.
    var lead: CGFloat = 0
    let title: Title
    let buttons: Buttons

    func body(content: Content) -> some View {
        #if os(macOS)
            content.modifier(BarWords(name: name)).overlay(alignment: .top) {
                row.frame(height: BarLine.high)
                    .background { MovesTheWindow() }
                    .padding(.bottom, Seam.wide)
                    .background { if ground.gray { FloatingBar() } else { Theme.bg } }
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
                PaneRow(back: back, hasButtons: hasButtons, aside: aside, lead: lead, title: title, beside: beside, buttons: buttons)
            }
        }
        .menuStyle(.button)
        .buttonStyle(BarIcon())
        .frame(height: BarLine.side)
    }

    /// The buttons of the projects and of the pane stand by themselves (`DeskTools`, `StandingSide`, `StandingToggle`).
    private var main: some View {
        BarPlaces(start: start - lead, end: end, column: Kit.pointer && feeds ? FeedStand.words : nil, lead: lead, follows: Kit.pointer && feeds) {
            HStack(spacing: BarLine.gap) { if host == .cover { CloseButton() } }
            title.environment(\.titleRoom, Kit.pick(360, pad: 360, mac: 640))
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
        let away = host == .column && nav.sideFolds && !nav.sideBeside
        guard Kit.pointer else { return BarLine.words + (away ? BarLine.side + BarLine.gap : 0) }
        if nav.sideBeside { return feeds ? FeedStand.side(slim: false) : BarLine.words }
        return lead + (away ? 74 : 43)
    }

    private var end: CGFloat { BarLine.inset + (host == .column && nav.hasPane && !nav.paneShown ? BarLine.side + BarLine.gap : 0) }
}

/// On a pane that floats there is no line for things to stop at: what scrolls goes away softly under the title.
private struct FloatingBar: View {
    private static let soft: CGFloat = 12

    var body: some View {
        VStack(spacing: 0) {
            Theme.panelTop
            LinearGradient(colors: [Theme.panelTop, Theme.panelTop.opacity(0)], startPoint: .top, endPoint: .bottom).frame(height: Self.soft)
        }
        .padding(.bottom, -Self.soft)
        .allowsHitTesting(false)
    }
}

/// What stands in the bar of a page: a button that closes it, the title and the page's own buttons. An iPad has the title in
/// the middle, and moves it aside only for buttons it would touch. A Mac has it in line with the words below.
private struct BarPlaces: Layout {
    let start: CGFloat
    let end: CGFloat
    /// As wide as the column of words the title stands in line with. Without one it stands at the start.
    let column: CGFloat?
    let lead: CGFloat
    /// The buttons belong to the title and stand right behind it.
    let follows: Bool

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize { proposal.replacingUnspecifiedDimensions() }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard subviews.count == 3 else { return }
        let (close, title, tail) = (subviews[0], subviews[1], subviews[2])
        let (before, behind) = (close.sizeThatFits(.unspecified).width, tail.sizeThatFits(.unspecified).width)
        let least = start + (before > 0 ? before + BarLine.gap : 0)
        let from = column.map { max(least, (bounds.width - $0) / 2 - lead) } ?? least
        let most = bounds.width - end - (behind > 0 ? behind + BarLine.gap : 0)
        let wide = title.sizeThatFits(ProposedViewSize(width: max(0, most - from), height: bounds.height)).width
        let x = Kit.pointer ? from : min(max((bounds.width - wide) / 2, from), max(from, most - wide))
        let last = follows ? min(x + wide, most + BarLine.gap) : bounds.width - end - behind
        place(close, at: start, wide: before, in: bounds)
        place(title, at: x, wide: wide, in: bounds)
        place(tail, at: last, wide: behind, in: bounds)
    }

    private func place(_ view: LayoutSubview, at x: CGFloat, wide: CGFloat, in bounds: CGRect) {
        view.place(at: CGPoint(x: bounds.minX + x, y: bounds.midY), anchor: .leading, proposal: ProposedViewSize(width: wide, height: bounds.height))
    }
}
