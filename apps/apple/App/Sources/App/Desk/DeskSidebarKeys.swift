import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct DeskSidebarKeys: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: String?
    @FocusState private var focused: Bool

    private static let places: [(key: String, route: Route)] = [("#inbox", .inbox), ("#agenda", .agenda), ("#machines", .machines)]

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

    private var open: String? {
        switch nav.tab {
        case .inbox, .search: Self.places[0].key
        case .agenda: Self.places[1].key
        case .machines: Self.places[2].key
        case .projects: project
        }
    }

    private func move(_ by: Int) -> KeyPress.Result {
        guard let next = Desk.neighbor(of: open, in: Self.places.map(\.key) + model.projects.map(\.id), by: by) else { return .handled }
        nav.select(Self.places.first { $0.key == next }?.route ?? .chat(next))
        return .handled
    }
}
