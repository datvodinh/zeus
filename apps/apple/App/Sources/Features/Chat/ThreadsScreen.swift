import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A project's threads as cards, what needs you first.
struct ThreadsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var query = ""

    private static let order = ["needs_you": 0, "working": 1, "paused": 2, "review_ready": 3, "failed": 4, "done": 5]

    var body: some View {
        let list = client.threads(project)
            .filter { query.isEmpty || $0.title.localizedCaseInsensitiveContains(query) }
            .sorted {
                let a = Self.order[$0.state] ?? 9
                let b = Self.order[$1.state] ?? 9
                return a != b ? a < b : $0.updatedMs > $1.updatedMs
            }
        let chat = client.chat(project)
        let any = !client.threads(project).isEmpty
        Loading(ready: chat.loaded, failed: client.loadFailure("threads", loaded: chat.loaded, model: model)) {
            if !any {
                StateView(scene: .threads, title: "No threads yet")
            } else if list.isEmpty {
                StateView(scene: .search, title: "No results for \u{201C}\(query)\u{201D}")
            } else {
                ScrollView {
                    LazyVGrid(
                        columns: [GridItem(.adaptive(minimum: Theme.mac ? 220 : 150), spacing: Theme.mac ? 18 : 12)],
                        spacing: Theme.mac ? 18 : 12
                    ) {
                        ForEach(list) { ThreadCard(thread: $0) }
                    }
                    .padding(.horizontal, Theme.mac ? 24 : Theme.S.edge)
                    .padding(.vertical, 8)
                    .region("threads-grid")
                }
                .refreshable { await client.refresh([Streams.chat(project)]) }
            }
        } skeleton: {
            GridSkeleton(dot: true)
        }
        .screen()
        .navigationTitle("Threads")
        .connectionCapsule()
        .searchable(text: $query)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button("Schedules") { nav.open(.schedules(project)) }
            }
        }
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }
}
