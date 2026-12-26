import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct OpenSignIn: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let card: String
    @State private var asks = false

    var body: some View {
        Button("Sign In") { Task { await open() } }
            .buttonStyle(.main.small)
            .disabled(asks)
            .accessibilityIdentifier("open-sign-in")
    }

    private func open() async {
        let inbox = client.inbox()
        if inbox.loaded, !inbox.logins.contains(where: { $0.id == card }) {
            asks = true
            defer { asks = false }
            guard await model.run(start) != nil else { return }
        }
        Later.shared.drop(card)
        nav.open(.inboxItem(card))
    }

    private var start: Params {
        let parts = card.split(separator: ":", maxSplits: 2).map(String.init)
        return .signInStart(
            .with {
                $0.harness = parts.count == 3 ? parts[1] : ""
                $0.machine = parts.last ?? ""
            })
    }
}
