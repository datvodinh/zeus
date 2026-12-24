import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct LiveHero: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.slim) private var slim
    let tv: ThreadView

    var body: some View {
        if let screen = tv.screen {
            let zoom = "screen:\(screen.run)"
            let radius: CGFloat = Kit.wide ? slim ? 10 : Kit.now.radius.inner : Kit.now.radius.card
            Button {
                nav.open(.desktop(client.desktop(of: screen.run)), from: zoom)
            } label: {
                ScreenView(run: screen.run, on: screen.live, radius: radius, waits: "Starting the screen").allowsHitTesting(false).contentShape(Theme.rounded(radius))
            }
            .buttonStyle(.press)
            .zooms(from: zoom)
            .frame(maxWidth: Kit.wide && !slim ? 480 : .infinity)
            .accessibilityLabel(tv.machine.isEmpty ? "Open the screen" : "Open the screen of \(tv.machine)")
            .accessibilityIdentifier("open-screen")
        }
    }
}

extension Client {
    func desktop(of run: String) -> String { fleet().desktops.first { !run.isEmpty && $0.run == run }?.id ?? "run:\(run)" }
}
