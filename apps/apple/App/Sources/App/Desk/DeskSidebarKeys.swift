import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The Mac's sidebar under the arrow keys (design system 06, The desk's keys): Up and Down open the place a row away,
/// as a sidebar's list does, and stop at its ends. A click in the sidebar gives it the keys.
struct DeskSidebarKeys: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    /// The project whose chat is in the main column.
    let project: String?
    @FocusState private var focused: Bool

    private static let inbox = "#inbox"
    private static let schedules = "#schedules"
    private static let machines = "#machines"

    func body(content: Content) -> some View {
        if DeskLook.pointer {
            content
                .focusable()
                .focusEffectDisabled()
                .focused($focused)
                .simultaneousGesture(TapGesture().onEnded { focused = true })
                .onKeyPress(.downArrow) { move(1) }
                .onKeyPress(.upArrow) { move(-1) }
        } else {
            content
        }
    }

    private var open: String? {
        switch nav.tab {
        case .inbox: Self.inbox
        case .schedules: Self.schedules
        case .machines: Self.machines
        default: project
        }
    }

    private func move(_ by: Int) -> KeyPress.Result {
        let rows = [Self.inbox, Self.schedules, Self.machines] + model.projects.map(\.id)
        guard let next = Desk.neighbor(of: open, in: rows, by: by) else { return .handled }
        switch next {
        case Self.inbox: nav.select(.inbox)
        case Self.schedules: nav.select(.schedules(""))
        case Self.machines: nav.select(.machines)
        default: nav.select(.chat(next))
        }
        return .handled
    }
}
