import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var deskTop: CGFloat = 8
}

struct DeskBar<Title: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(\.deskTop) private var top
    @Environment(\.paneRoom) private var room
    @Environment(Nav.self) private var nav
    var back: (() -> Void)?
    let hasButtons: Bool
    var beside: [AnyView] = []
    var choice: AnyView?
    var middle = false
    var feeds = false
    let title: Title
    let buttons: Buttons

    func body(content: Content) -> some View {
        content
            .safeAreaInset(edge: .top, spacing: 0) {
                row.id(covered).transition(.identity).padding(.top, top)
                    .background { Color.clear.contentShape(Rectangle()).onTapGesture {}.accessibilityHidden(true) }
                    .background(alignment: .top) { if place == .page, !feeds { TopShade(above: top + 4) } }
            }
    }

    @ViewBuilder private var row: some View {
        Group {
            if place == .page {
                main
            } else {
                HStack(spacing: BarLine.gap) {
                    if hidden, back != nil { SideToggle().buttonStyle(BarIcon()) }
                    PaneRow(room: room, end: end, back: back, hasButtons: hasButtons, title: title, beside: beside, buttons: buttons)
                }
                .padding(.leading, BarLine.inset)
            }
        }
        .frame(height: BarLine.side)
        .padding(.top, BarLine.inset)
        .frame(height: BarLine.high, alignment: .top)
    }

    /// The pane's own button stands over its bar (`StandingToggle`).
    private var end: CGFloat { BarLine.inset + (place == .pane ? BarLine.side + BarLine.gap : 0) }
    private var edge: CGFloat { host == .column ? BarLine.panel : 0 }
    private var hidden: Bool { host == .column && (!nav.sideShown || nav.tight) }
    private var standing: Bool { host == .column && nav.hasPane && !nav.paneShown }

    private var main: some View {
        ZStack {
            ends
            if middle { title.padding(.horizontal, 2 * BarLine.gap + BarLine.inset + BarLine.side).frame(maxWidth: .infinity) }
        }
    }

    private var ends: some View {
        HStack(spacing: BarLine.gap) {
            if host == .cover { CloseButton() }
            if hidden { SideToggle().padding(.leading, edge) }
            if !middle { title.layoutPriority(1) }
            Spacer(minLength: 0)
            choice
            ForEach(beside.indices, id: \.self) { beside[$0] }
            if hasButtons { buttons }
        }
        .menuStyle(.button)
        .buttonStyle(BarIcon())
        .frame(height: BarLine.side)
        .padding(.leading, BarLine.inset)
        .padding(.trailing, edge + BarLine.inset + (standing ? BarLine.side + BarLine.gap : 0))
        .containerCornerOffset(hidden || host == .cover ? .leading : [], sizeToFit: true)
    }
}
