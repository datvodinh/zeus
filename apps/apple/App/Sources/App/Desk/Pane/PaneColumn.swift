import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The pane. One that slides away does it with the pages it had, whatever place of the app comes in its stead.
struct PaneColumn: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var held = Held<PaneStand>()
    @State private var turns = Turns()

    var body: some View {
        let stand = held(PaneStand(nav, project: nav.chat(of: model.projects)), while: nav.paneShown)
        let turns = turns.turned(to: "\(stand.floats)", on: stand.tab)
        ZStack {
            PaneGround(stand: stand, shown: nav.paneShown)
                .zIndex(-Double(turns.count))
                .id(stand.floats)
                .transition(Takeover(covers: true))
        }
        .transaction(value: stand.tab) { $0.animation = .place }
        .region("pane")
    }
}

/// What the pane has open, and the place of the app that is for.
@MainActor
private struct PaneStand {
    let tab: PhoneTab
    let home: String
    let floats: Bool
    let layers: [PaneLayer]

    init(_ nav: Nav, project: String?) {
        (tab, home, floats) = (nav.tab, nav.home, nav.paneFloats)
        let root = project.map { [Route.overview($0)] } ?? []
        layers = (root + nav.current).enumerated().map { PaneLayer(depth: $0, route: $1) }.suffix(3)
    }

    /// Beside the chats of a Mac, which are there at once, so is what belongs to them.
    var place: String { tab == .projects && Kit.pointer ? "projects" : home }
}

private struct PaneLayer: Identifiable {
    let depth: Int
    let route: Route
    /// The overviews of all projects are one page on a Mac, and so are its threads. It keeps those you were in (`KeptPages`).
    var id: String {
        switch route {
        case .overview where Kit.pointer: "\(depth)"
        case .thread where Kit.pointer: "\(depth) thread"
        default: "\(depth) \(route)"
        }
    }
}

private struct PaneGround: View {
    let stand: PaneStand
    let shown: Bool

    var body: some View {
        let pages = PanePages(stand: stand, shown: shown)
            .modifier(TopFade())
            .environment(\.barPlace, .pane)
            .environment(\.deskTab, stand.tab)
            .transformEnvironment(\.covered) { if !shown { $0 = true } }
            .environment(\.slim, true)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        Group {
            if stand.floats { pages.modifier(FloatingPane()) } else { pages.modifier(StandingPane()) }
        }
        .background(Theme.bg.ignoresSafeArea())
    }
}

/// A column of the window, with the page's own color and a line beside it.
private struct StandingPane: ViewModifier {
    func body(content: Content) -> some View {
        content
            .environment(\.ground, .pane)
            .clippedAside()
            .overlay(alignment: .leading) { Seam(.vertical).ignoresSafeArea() }
    }
}

private struct PanePages: View {
    @State private var stands = false
    let stand: PaneStand
    let shown: Bool

    var body: some View {
        ZStack { pages(stand.layers).id(stand.place).transition(Takeover()) }
            .transaction(value: stand.tab) { $0.animation = .place }
            .animation(stands ? .settle : nil, value: stand.place)
            .task(id: shown) {
                stands = false
                guard shown else { return }
                try? await Task.sleep(for: .milliseconds(450))
                if !Task.isCancelled { stands = true }
            }
    }

    private func pages(_ layers: [PaneLayer]) -> some View {
        ZStack {
            ForEach(layers) { layer in
                let under = layer.id != layers.last?.id
                RouteView(route: layer.route)
                    .modifier(KeepsWidth(least: under ? 1 : .infinity, side: .trailing))
                    .modifier(KeepsRoom(on: under))
                    .offset(x: under ? -24 : 0)
                    .opacity(under ? 0 : 1)
                    .allowsHitTesting(!under)
                    .accessibilityHidden(true, isEnabled: under)
                    .transformEnvironment(\.covered) { if under { $0 = true } }
                    .transition(Deeper(by: layer.depth == 0 ? 0 : 24))
            }
        }
        .transaction(value: stand.home) { $0.animation = nil }
        .animation(stands ? .travel : nil, value: layers.map(\.id))
    }
}

/// A page under another one hears of no other width, since it keeps its own.
private struct KeepsRoom: ViewModifier {
    private final class Last {
        var room: PageRoom?
    }

    @Environment(\.pageRoom) private var room
    @State private var last = Last()
    let on: Bool

    func body(content: Content) -> some View {
        if !on { last.room = room }
        return content.environment(\.pageRoom, last.room)
    }
}

private struct Deeper: Transition {
    let by: CGFloat

    func body(content: Content, phase: TransitionPhase) -> some View {
        content
            .offset(x: phase.isIdentity ? 0 : by)
            .opacity(phase.isIdentity ? 1 : 0)
            .allowsHitTesting(phase.isIdentity)
            .transformEnvironment(\.covered) { if !phase.isIdentity { $0 = true } }
    }
}
