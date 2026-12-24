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
            .environment(\.covered, Kit.pointer && !nav.paneShown)
            .modifier(DeskSheet(slim: true))
            .background(Theme.bg.ignoresSafeArea())
            .region("pane")
    }
}

#if os(macOS)
    private struct PanePages: View {
        @Environment(Nav.self) private var nav
        let project: String?

        private struct Layer: Identifiable {
            let depth: Int
            let route: Route
            var id: String { "\(depth) \(route)" }
        }

        private var layers: [Layer] {
            let root = nav.tab == .projects ? project.map { [Route.overview($0)] } ?? [] : []
            return (root + nav.current).enumerated().map { Layer(depth: $0, route: $1) }
        }

        var body: some View {
            let layers = layers
            ZStack {
                ForEach(layers) { layer in
                    let under = layer.depth < layers.count - 1
                    RouteView(route: layer.route)
                        .offset(x: under ? -24 : 0)
                        .opacity(under ? 0 : 1)
                        .allowsHitTesting(!under)
                        .accessibilityHidden(under)
                        .transformEnvironment(\.covered) { if under { $0 = true } }
                        .transition(Deeper(by: layer.depth == 0 ? 0 : 24))
                }
            }
            .animation(.travel, value: layers.map(\.id))
            .modifier(Arrives(by: 0))
            .id(nav.home)
        }
    }

    private struct Deeper: Transition {
        let by: CGFloat

        func body(content: Content, phase: TransitionPhase) -> some View {
            content
                .offset(x: phase.isIdentity ? 0 : by)
                .opacity(phase.isIdentity ? 1 : 0)
                .transformEnvironment(\.covered) { if !phase.isIdentity { $0 = true } }
        }
    }
#else
    private struct PanePages: View {
        @Environment(Nav.self) private var nav
        let project: String?

        var body: some View {
            NavigationStack(path: deeper) {
                Group { if let root { RouteView(route: root) } }.navigationDestination(for: Route.self) { RouteView(route: $0) }
            }
            .id("\(nav.home) \(nav.tab == .projects ? "" : root.map { "\($0)" } ?? "")")
        }

        private var root: Route? { nav.tab == .projects ? project.map(Route.overview) : nav.current.first }

        private var deeper: Binding<[Route]> {
            let path = nav.path(nav.tab)
            guard nav.tab != .projects else { return path }
            return Binding(get: { Array(path.wrappedValue.dropFirst()) }, set: { path.wrappedValue = path.wrappedValue.prefix(1) + $0 })
        }
    }
#endif
