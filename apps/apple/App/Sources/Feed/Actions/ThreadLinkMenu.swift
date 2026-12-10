import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Holding a thread link (design system 06): the link lifts into a peek of the thread, with Open, then Resolve or
/// Reopen, and Stop while it runs, the same actions as the thread's ··· menu. A tap still opens the thread.
struct ThreadLinkMenu: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String

    func body(content: Content) -> some View {
        if id.isEmpty {
            content
        } else {
            content.contextMenu {
                let state = client.thread(id).thread?.state ?? ""
                Button("Open", systemImage: "arrow.up.forward") { nav.open(.thread(id)) }
                    .accessibilityIdentifier("hold-open-thread")
                if state == "done" {
                    Button("Reopen", systemImage: "arrow.uturn.backward") { Task { await ThreadMore.act(id, "reopen", model: model) } }
                        .accessibilityIdentifier("hold-reopen-thread")
                } else {
                    Button("Resolve", systemImage: "checkmark") { Task { await ThreadMore.act(id, "resolve", model: model) } }
                        .accessibilityIdentifier("hold-resolve-thread")
                }
                if ["working", "needs_you", "paused", "review_ready"].contains(state) {
                    Divider()
                    Button("Stop", systemImage: "stop", role: .destructive) {
                        Task { await ThreadMore.act(id, "stop", model: model, undo: false) }
                    }
                    .accessibilityIdentifier("hold-stop-thread")
                }
            } preview: {
                ThreadPeek(thread: client.thread(id).thread)
            }
        }
    }
}

/// The lifted thread link: its title, where it stands and its latest words.
struct ThreadPeek: View {
    let thread: ThreadVm?

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(thread?.title ?? "Thread")
                .font(.scaled(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(2)
            Text(status)
                .font(.scaled(size: 15))
                .foregroundStyle(Theme.text2)
            if let latest = thread?.latest, !latest.isEmpty {
                Text(Prose.plain(latest))
                    .font(.scaled(size: 15))
                    .foregroundStyle(Theme.text2)
                    .lineLimit(3)
            }
        }
        .padding(16)
        .frame(width: 320, alignment: .leading)
        .background(Theme.bg2)
        .accessibilityIdentifier("thread-peek")
    }

    private var status: String {
        guard let t = thread else { return "Starting" }
        switch t.state {
        case "working": return t.planTotal > 0 ? "Working · step \(t.planNow) of \(t.planTotal)" : "Working"
        case "needs_you": return "Needs you"
        case "review_ready": return "Ready for review"
        case "done": return "Done"
        case "failed": return "Failed"
        case "paused": return "Paused"
        default: return "Starting"
        }
    }
}

extension View {
    func threadLinkMenu(_ id: String) -> some View { modifier(ThreadLinkMenu(id: id)) }
}
