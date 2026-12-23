import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct LiveHero: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.ground) private var ground
    let tv: ThreadView

    var body: some View {
        if let screen = tv.screen {
            let zoom = "screen:\(screen.run)"
            let pane = ground == .pane
            let radius: CGFloat = Kit.wide ? pane ? 10 : Kit.now.radius.inner : Kit.now.radius.card
            Button {
                nav.open(.desktop(client.desktop(of: screen.run)), from: zoom)
            } label: {
                ScreenView(run: screen.run, on: screen.live, radius: radius, waits: "Starting the screen").allowsHitTesting(false).contentShape(Theme.rounded(radius))
            }
            .buttonStyle(.press)
            .zooms(from: zoom)
            .frame(maxWidth: Kit.wide && !pane ? 480 : .infinity)
            .accessibilityLabel(tv.machine.isEmpty ? "Open the screen" : "Open the screen of \(tv.machine)")
            .accessibilityIdentifier("open-screen")
        }
    }
}

extension Client {
    func desktop(of run: String) -> String { fleet().desktops.first { !run.isEmpty && $0.run == run }?.id ?? "run:\(run)" }
}
