import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var deskTop: CGFloat = 8
}

struct DeskBar<Title: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.deskTop) private var top
    @Environment(\.paneRoom) private var room
    @Environment(\.covered) private var covered
    @Environment(Nav.self) private var nav
    var back: (() -> Void)?
    let hasButtons: Bool
    var beside: [AnyView] = []
    var choice: AnyView?
    let title: Title
    let buttons: Buttons

    func body(content: Content) -> some View {
        content
            .safeAreaInset(edge: .top, spacing: 0) {
                row.id(HitLogs.kind >= 2 && covered).transition(.identity).padding(.top, top)
                    .background { Color.clear.contentShape(Rectangle()).onTapGesture {}.accessibilityHidden(true) }
                    .background(alignment: .top) { TopShade(above: place == .page ? top - 8 : top) }
            }
    }

    @ViewBuilder private var row: some View {
        if place == .page {
            main.frame(height: 48, alignment: .top)
        } else {
            HStack(spacing: 0) {
                if hidden, back != nil { SideToggle().buttonStyle(BarIcon()) }
                PaneRow(room: room, end: place == .pane ? 42 : 10, back: back, hasButtons: hasButtons, title: title, beside: beside, buttons: buttons)
            }
            .padding(.leading, 10)
            .frame(height: 52)
        }
    }

    private var hidden: Bool { host == .column && (!nav.sideShown || nav.tight) }
    private var standing: Bool { host == .column && nav.hasPane && !nav.paneShown }

    private var main: some View {
        HStack(spacing: 8) {
            if host == .cover { CloseButton() }
            if hidden { SideToggle() }
            title.layoutPriority(1)
            Spacer(minLength: 0)
            choice
            ForEach(beside.indices, id: \.self) { beside[$0] }
            if hasButtons { buttons }
        }
        .menuStyle(.button)
        .buttonStyle(BarIcon(glass: true))
        .frame(height: 44)
        .padding(.leading, 12)
        .padding(.trailing, standing ? 64 : 12)
        .containerCornerOffset(hidden || host == .cover ? .leading : [], sizeToFit: true)
    }
}
