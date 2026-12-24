import ClientKit
import DesignSystem
import SwiftUI

enum BarHost { case alone, column, cover }

extension EnvironmentValues {
    @Entry var barHost = BarHost.alone
    @Entry var covered = false
}

struct BarLead: ToolbarContent {
    let closes: Bool
    let side: Bool

    var body: some ToolbarContent {
        if closes {
            ToolbarItem(placement: .navigation) { CloseButton() }
            ToolbarSpacer(.fixed, placement: .navigation)
        }
        if side {
            ToolbarItem(placement: .navigation) { SideToggle() }
            ToolbarSpacer(.fixed, placement: .navigation)
        }
    }
}

struct BarTail: ToolbarContent {
    let pane: Bool

    var body: some ToolbarContent {
        if pane {
            ToolbarSpacer(.fixed, placement: .primaryAction)
            ToolbarItem(placement: .primaryAction) { PaneToggle() }
        }
    }
}

struct SideToggle: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let shown = nav.sideShown
        let what = shown ? "Hide Sidebar" : "Show Sidebar"
        let waiting = shown ? 0 : client.inbox().waiting
        Button {
            withAnimation(.travel) { nav.showSide(!shown) }
        } label: {
            Image(systemName: "sidebar.left").overlay(alignment: .topTrailing) {
                if waiting > 0 {
                    Badge(waiting)
                        .fixedSize()
                        .padding(2)
                        .background(Theme.bg, in: .capsule)
                        .alignmentGuide(.trailing) { $0.width * 0.42 }
                        .alignmentGuide(.top) { $0.height * 0.62 }
                        .accessibilityHidden(true)
                }
            }
        }
        .help("\(what) (\u{2303}\u{2318}S)")
        .accessibilityLabel(what)
        .accessibilityValue(waiting > 0 ? "\(waiting) waiting" : "")
        .accessibilityIdentifier(shown ? "hide-sidebar" : "show-sidebar")
    }
}
