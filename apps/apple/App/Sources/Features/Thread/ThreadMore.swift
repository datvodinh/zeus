import ClientKit
import DesignSystem
import SwiftUI

/// A thread's ··· menu: Open in New Window (the Mac, while the screen is live) and Pause, then New Thread and
/// Details, then Resolve and Stop. On iPhone it ends the thread's header row; on the desk it sits in the toolbar
/// beside the threads button while the pane shows the thread.
struct ThreadMore: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    #if os(macOS)
        @Environment(\.openWindow) private var openWindow
    #endif
    let id: String

    var body: some View {
        let tv = client.thread(id)
        let t = tv.thread
        let state = t?.state ?? ""
        let pausable = state == "paused" || (state == "working" && t?.active == true)
        #if os(macOS)
            let window = tv.screen?.live == true
        #else
            let window = false
        #endif
        Menu {
            if pausable || window {
                Section {
                    #if os(macOS)
                        if window {
                            Button("Open in New Window", systemImage: "macwindow") { openWindow(id: MacScenes.screen, value: id) }
                                .accessibilityIdentifier("open-in-new-window")
                        }
                    #endif
                    if state == "paused" {
                        Button("Resume", systemImage: "play") { Task { await Self.act(id, "resume", model: model, undo: false) } }
                            .accessibilityIdentifier("resume")
                    } else if pausable {
                        Button("Pause", systemImage: "pause") { Task { await Self.act(id, "pause", model: model, undo: false) } }
                            .accessibilityIdentifier("pause-thread")
                    }
                }
            }
            Section {
                Button("New Thread", systemImage: "plus") { afterMenu { nav.newThreadFrom = id } }
                    .accessibilityIdentifier("new-thread")
                Button("Details", systemImage: "info.circle") { afterMenu { nav.inspector = true } }
                    .accessibilityIdentifier("toggle-details")
                #if os(iOS)
                    Button(Follows.shared.ids.contains(id) ? "Stop Following" : "Follow on Lock Screen", systemImage: "lock") {
                        Follows.shared.toggle(id)
                    }
                    .accessibilityIdentifier("follow")
                #endif
            }
            Section {
                if state == "done" {
                    Button("Reopen", systemImage: "arrow.uturn.backward") { Task { await Self.act(id, "reopen", model: model) } }
                        .accessibilityIdentifier("reopen")
                } else {
                    Button("Resolve", systemImage: "checkmark") { Task { await Self.act(id, "resolve", model: model) } }
                        .accessibilityIdentifier("resolve")
                }
                if ["working", "needs_you", "paused", "review_ready"].contains(state) {
                    Button("Stop", systemImage: "stop", role: .destructive) { Task { await Self.act(id, "stop", model: model, undo: false) } }
                        .accessibilityIdentifier("stop-thread")
                }
            }
        } label: {
            #if os(macOS)
                Image(systemName: "ellipsis")
            #else
                if nav.desk {
                    Image(systemName: "ellipsis")
                } else {
                    Image(systemName: "ellipsis").font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                        .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                        .kitTouch()
                        .accessibilityLabel("More")
                }
            #endif
        }
        // On the desk it is a toolbar button the system draws, like the buttons beside it.
        #if os(macOS)
            .menuIndicator(.hidden)
        #else
            .modifier(OwnCircle(on: !nav.desk))
        #endif
        .accessibilityLabel("More")
        .accessibilityIdentifier("thread-more")
    }

    /// A sheet opened from the menu waits for the menu to finish closing; presenting during it shows nothing.
    private func afterMenu(_ open: @escaping @MainActor () -> Void) {
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(350))
            open()
        }
    }

    /// Resolve, reopen, stop, pause or resume a thread. Resolve and Reopen offer Undo.
    @MainActor
    static func act(_ id: String, _ action: String, model: AppModel, undo: Bool = true) async {
        guard
            await model.run(
                .threadAct(
                    .with {
                        $0.thread = id
                        $0.action = action
                    })) != nil
        else { return }
        if undo {
            model.show(action == "resolve" ? "Resolved" : "Reopened", action: "Undo") {
                Task { await act(id, action == "resolve" ? "reopen" : "resolve", model: model, undo: false) }
            }
        }
    }
}

#if os(iOS)
    /// The iPhone's ··· draws its own glass circle in the thread's header row.
    private struct OwnCircle: ViewModifier {
        let on: Bool

        func body(content: Content) -> some View {
            if on {
                content.buttonStyle(.plain).glassEffect(Theme.glass, in: .circle)
            } else {
                content
            }
        }
    }
#endif
