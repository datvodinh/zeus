import ClientKit
import DesignSystem
import SwiftUI

struct PaneColumn: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        let _ = noted("pane-column")
        PanePages()
            .modifier(TopFade())
            .environment(\.barPlace, .pane)
            .environment(\.covered, !nav.paneShown)
            .modifier(DeskSheet(slim: true))
            .background(Theme.bg.ignoresSafeArea())
            .region("pane")
    }
}

private struct PanePages: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var stands = false

    private struct Layer: Identifiable {
        let depth: Int
        let route: Route
        /// The overview is one page for all projects. It keeps the lists of each (`Stays`). So is a Mac's thread, which
        /// keeps those you were in (`KeptPages`).
        var id: String {
            switch route {
            case .overview: "\(depth)"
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
        let _ = noted("pane-pages")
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
