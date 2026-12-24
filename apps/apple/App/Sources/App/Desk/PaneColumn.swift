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
        let layers = HitLogs.kind == 4 ? Array(layers.suffix(1)) : layers
        ZStack {
            ForEach(layers) { layer in
                let under = layer.id != layers.last?.id
                RouteView(route: layer.route)
                    .onAppear { HitLogs.say("on \(layer.id.prefix(30))") }
                    .onDisappear { HitLogs.say("gone \(layer.id.prefix(30))") }
                    .offset(x: under ? -24 : 0)
                    .opacity(under ? 0 : 1)
                    .allowsHitTesting(HitLogs.kind == 2 ? true : !under)
                    .accessibilityHidden(true, isEnabled: under)
                    .transformEnvironment(\.covered) { if under { $0 = true } }
                    .transition(Deeper(by: layer.depth == 0 ? 0 : 24, name: String(layer.id.prefix(30))))
            }
        }
        .animation(stands ? .travel : nil, value: layers.map(\.id))
        .onChange(of: layers.map(\.id)) { HitLogs.say("layers \($1.map { $0.prefix(20) })") }
        .modifier(Arrives(by: 0))
        .id(nav.home)
        .task(id: nav.paneShown) {
            stands = false
            guard nav.paneShown else { return }
            try? await Task.sleep(for: .milliseconds(450))
            if !Task.isCancelled { stands = true }
        }
    }
}

private struct Deeper: Transition {
    let by: CGFloat
    let name: String

    func body(content: Content, phase: TransitionPhase) -> some View {
        let _ = HitLogs.say("phase \(name) \(phase)")
        content
            .offset(x: phase.isIdentity ? 0 : by)
            .opacity(phase.isIdentity ? 1 : 0)
            .allowsHitTesting(HitLogs.kind == 1 || HitLogs.kind == 3 ? true : phase.isIdentity)
            .transformEnvironment(\.covered) { if !phase.isIdentity, HitLogs.kind != 3 { $0 = true } }
    }
}

@MainActor
enum HitLogs {
    static var kind: Int {
        #if os(iOS)
            HitLog.kind
        #else
            0
        #endif
    }

    static func say(_ s: String) {
        #if os(iOS)
            HitLog.shared.say(s)
        #endif
    }
}
