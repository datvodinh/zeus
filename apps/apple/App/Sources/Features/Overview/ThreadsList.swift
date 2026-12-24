import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ThreadsList: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var all = false
    private static let shown = 20

    private struct Ranked {
        let t: ThreadVm
        let asked: Bool
        let rank: Int
    }

    var body: some View {
        let chat = client.chat(project)
        let ranked = ranked(chat)
        let open = ranked.filter { $0.rank < 4 }
        let done = ranked.filter { $0.rank == 4 }
        Loading(ready: chat.loaded, failed: client.loadFailure("the threads", loaded: chat.loaded, model: model)) {
            if ranked.isEmpty {
                Empty("No threads yet", project: project, item: "pencil").screen()
            } else {
                Listed {
                    rows(open)
                    if !open.isEmpty, !done.isEmpty { ListHead("Done") }
                    rows(all ? done : Array(done.prefix(Self.shown)))
                    if done.count > Self.shown, !all {
                        Button("Show All") { withAnimation(.settle) { all = true } }
                            .buttonStyle(.quiet.wide)
                            .padding(.horizontal, 16)
                            .padding(.top, 14)
                            .accessibilityIdentifier("overview-more-done")
                    }
                }
                .animation(.settle, value: ranked.map { "\($0.t.id) \($0.rank)" })
                .refreshable { await client.refresh([Streams.chat(project)]) }
            }
        } skeleton: {
            ThreadBones()
        }
        .region("threads-grid")
    }

    private func ranked(_ chat: ChatView) -> [Ranked] {
        let asked = Set(chat.items.openQuestions.map(\.thread))
        return chat.threads
            .map { Ranked(t: $0, asked: asked.contains($0.id), rank: rank($0.phase(asked: asked.contains($0.id)))) }
            .sorted { $0.rank == $1.rank ? $0.t.updatedMs > $1.t.updatedMs : $0.rank < $1.rank }
    }

    private func rank(_ phase: ThreadIs) -> Int {
        switch phase {
        case .asks: 0
        case .failed: 1
        case .busy, .waits: 2
        case .paused: 3
        case .done: 4
        }
    }

    private func rows(_ list: [Ranked]) -> some View {
        ForEach(list, id: \.t.id) { r in
            ThreadRow(t: r.t, asked: r.asked).contextMenu { ThreadMenu(id: r.t.id, state: r.t.state, model: model, nav: nav) }
        }
    }
}
