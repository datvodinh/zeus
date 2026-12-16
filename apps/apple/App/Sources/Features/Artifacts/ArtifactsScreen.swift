import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Every artifact of a project, newest first, two to a row (See all).
struct ArtifactsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        let chat = client.chat(project)
        Loading(ready: chat.loaded, failed: client.loadFailure("artifacts", loaded: chat.loaded, model: model)) {
            if chat.artifacts.isEmpty {
                StateView(scene: .files, title: "No artifacts yet", line: "Docs and pages a thread publishes show here.")
                    .region("artifacts-empty")
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        // The pane has no title bar: the page says what it is.
                        if nav.desk { OverviewLabel(title: "Artifacts", count: chat.artifacts.count, top: 4) }
                        LazyVGrid(columns: [GridItem(.flexible(), spacing: 12), GridItem(.flexible(), spacing: 12)], alignment: .leading, spacing: 18) {
                            ForEach(chat.artifacts, id: \.name) { ArtifactPreview(a: $0, tile: nav.desk ? 130 : 118, margin: 12) }
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.top, 8)
                    .padding(.bottom, 40)
                }
                .refreshable { await client.refresh([Streams.chat(project)]) }
                .region("artifacts-grid")
            }
        } skeleton: {
            GridSkeleton(dot: true)
        }
        .screen()
        .navigationTitle("Artifacts")
        .inlineTitle()
        .region("artifacts-screen")
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }
}
