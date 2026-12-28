import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The name of a thread. A tap opens it, and a hold has its menu.
struct ThreadName: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.feedPlace) private var place
    let thread: String
    let title: String
    let side: Curve.Side
    var state: String?
    var at: ThreadTarget?
    var goesOn = false

    var body: some View {
        let words = [place.titles[thread] ?? "", title].first { !$0.isEmpty } ?? "Thread"
        Button {
            if let at { nav.openThread(thread, at: at) } else { nav.open(.thread(thread)) }
        } label: {
            Curved(words: words, side: side, on: Kit.wide && nav.top(.thread(thread)), goesOn: goesOn)
        }
        .buttonStyle(.lightPress)
        .contextMenu {
            ThreadMenu(id: thread, state: state ?? client.thread(thread).thread?.state ?? "", model: model, nav: nav)
        }
        .accessibilityIdentifier(side == .above ? "connector" : "thread-chip")
    }
}
