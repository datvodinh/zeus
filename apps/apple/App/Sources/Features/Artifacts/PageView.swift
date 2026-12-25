import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct PageView: View {
    @Environment(Client.self) private var client
    @Environment(\.barPlace) private var place
    let a: ArtifactVm
    let rowsMs: Int64
    @State private var url: URL?
    @State private var err = ""
    @State private var tries = 0
    @State private var drawn = false

    var body: some View {
        Group {
            if !err.isEmpty {
                CantOpen(name: a.title, why: err) { tries += 1 }.region("artifact-failed")
            } else if let url {
                web(url)
            } else {
                Color.clear
            }
        }
        .task(id: tries) {
            do {
                url = try await ArtifactLoad.page(client.base, a)
                err = ""
            } catch {
                if !Task.isCancelled { err = ArtifactLoad.words(error) }
            }
        }
    }

    @ViewBuilder private func web(_ url: URL) -> some View {
        let rows = ArtifactRowsLink(client: client, project: a.project, name: a.name, writes: true, rowsMs: rowsMs)
        let web = ArtifactWeb(url: url, rows: rows) { withAnimation(.fade) { drawn = true } }
            .background(Theme.paper)
            .opacity(drawn ? 1 : 0)
            .accessibilityIdentifier("artifact-page")
        if place == .pane {
            web.clipShape(Theme.rounded(10)).padding(.horizontal, 8).padding(.bottom, 8)
        } else {
            web.ignoresSafeArea(.container, edges: Kit.wide ? .bottom : .all)
        }
    }
}
