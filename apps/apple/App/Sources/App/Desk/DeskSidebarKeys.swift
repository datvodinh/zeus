import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// Up and Down go from one icon of the strip to the next, or from one project to the next.
struct DeskSidebarKeys: ViewModifier {
    enum Over { case places, projects }

    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @FocusState private var focused: Bool
    let over: Over

    private static let places: [PhoneTab] = [.projects, .inbox, .agenda, .machines, .agents, .keys]

    func body(content: Content) -> some View {
        if Kit.pointer {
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

    private func move(_ by: Int) -> KeyPress.Result {
        switch over {
        case .places: goes(by)
        case .projects:
            if let next = Desk.neighbor(of: nav.opened(of: model.projects), in: model.projects.map(\.id), by: by) { nav.select(.chat(next)) }
        }
        return .handled
    }

    private func goes(_ by: Int) {
        guard let at = Self.places.firstIndex(of: nav.tab), Self.places.indices.contains(at + by) else { return }
        switch Self.places[at + by] {
        case .inbox: nav.select(.inbox)
        case .agenda: nav.select(.agenda)
        case .machines: nav.select(.machines)
        case .agents: nav.select(.agents)
        case .keys: nav.select(.credentials)
        case .projects, .search: nav.selectProjects()
        }
    }
}
