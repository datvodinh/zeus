import AppRules
import DesignSystem
import SwiftUI

struct PaneColumn: View {
    @Environment(Nav.self) private var nav
    let project: String?

    var body: some View {
        PanePages(project: project)
            .modifier(TopFade())
            .environment(\.barPlace, .pane)
            .environment(\.covered, !nav.paneShown)
            .modifier(DeskSheet(slim: true))
            .background(Theme.bg.ignoresSafeArea())
            .region("pane")
    }
}

private struct PanePages: View {
    @Environment(Nav.self) private var nav
    let project: String?
    @State private var stands = false

    private struct Layer: Identifiable {
        let depth: Int
        let route: Route
        var id: String { "\(depth) \(route)" }
    }

    private static let alive = 3

    private var layers: [Layer] {
        let root = nav.tab == .projects ? project.map { [Route.overview($0)] } ?? [] : []
        return (root + nav.current).enumerated().map { Layer(depth: $0, route: $1) }.suffix(Self.alive)
    }

    var body: some View {
        ZStack { pages(layers).id(nav.home).transition(Takeover()) }
            .animation(stands ? .settle : nil, value: nav.home)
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
                    .offset(x: under ? -24 : 0)
                    .opacity(under ? 0 : 1)
                    .allowsHitTesting(!under)
                    .accessibilityHidden(true, isEnabled: under)
                    .transformEnvironment(\.covered) { if under { $0 = true } }
                    .transition(Deeper(by: layer.depth == 0 ? 0 : 24))
            }
        }
        .animation(stands ? .travel : nil, value: layers.map(\.id))
        .environment(\.paneArrives, !stands)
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
