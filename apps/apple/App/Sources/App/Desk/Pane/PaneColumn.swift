import ClientKit
import DesignSystem
import SwiftUI

struct PaneColumn: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        let pages = PanePages()
            .modifier(TopFade())
            .environment(\.barPlace, .pane)
            .environment(\.covered, !nav.paneShown)
            .environment(\.slim, true)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        Group {
            if nav.paneFloats { pages.modifier(FloatingPane()) } else { pages.modifier(StandingPane()) }
        }
        .background(Theme.bg.ignoresSafeArea())
        .region("pane")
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
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var stands = false

    private struct Layer: Identifiable {
        let depth: Int
        let route: Route
        /// The overviews of all projects are one page on a Mac, and so are its threads. It keeps those you were in
        /// (`KeptPages`).
        var id: String {
            switch route {
            case .overview where Kit.pointer: "\(depth)"
            case .thread where Kit.pointer: "\(depth) thread"
            default: "\(depth) \(route)"
            }
        }
    }

    private static let alive = 3

    private var layers: [Layer] {
        let root = nav.chat(of: model.projects).map { [Route.overview($0)] } ?? []
        return (root + nav.current).enumerated().map { Layer(depth: $0, route: $1) }.suffix(Self.alive)
    }

    /// Beside the chats of a Mac, which are there at once, so is what belongs to them.
    private var place: String { nav.tab == .projects && Kit.pointer ? "projects" : nav.home }

    var body: some View {
        ZStack { pages(layers).id(place).transition(Takeover()) }
            .animation(stands ? .settle : nil, value: place)
            .task(id: nav.paneShown) {
                stands = false
                guard nav.paneShown else { return }
                try? await Task.sleep(for: .milliseconds(450))
                if !Task.isCancelled { stands = true }
            }
    }

    private func pages(_ layers: [Layer]) -> some View {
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
        .transaction(value: nav.home) { $0.animation = nil }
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
